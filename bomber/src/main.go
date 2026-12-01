package main

import (
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page string

var (
	mu       sync.Mutex
	conn     *PG
	started  = time.Now()
	pseudoRe = regexp.MustCompile(`^[A-Za-z0-9_.-]{2,20}$`)
	hexRe    = regexp.MustCompile(`^[0-9a-f]{32,64}$`)
	partie   = NouvellePartie()
)

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func hostname() string {
	if b, err := os.ReadFile("/host/hostname"); err == nil {
		return strings.TrimSpace(string(b))
	}
	h, _ := os.Hostname()
	return h
}

func q(sql string) ([][]string, error) {
	mu.Lock()
	defer mu.Unlock()
	for try := 0; try < 2; try++ {
		if conn == nil {
			c, err := Connect(env("DB_HOST", "db")+":"+env("DB_PORT", "5432"), env("DB_USER", "bomber"), env("DB_PASSWORD", "bomber"), env("DB_NAME", "bomber"))
			if err != nil {
				return nil, err
			}
			conn = c
		}
		rows, err := conn.Query(sql)
		if err != nil && !strings.HasPrefix(err.Error(), "postgres") {
			conn.Close()
			conn = nil
			continue
		}
		return rows, err
	}
	return nil, fmt.Errorf("base injoignable")
}

func lit(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
func randHex(n int) string { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }
func hashPw(salt, pw string) string { h := sha256.Sum256([]byte(salt + ":" + pw)); return hex.EncodeToString(h[:]) }

func initDB() {
	for {
		_, err := q(`CREATE TABLE IF NOT EXISTS joueurs (id SERIAL PRIMARY KEY, pseudo TEXT UNIQUE NOT NULL, sel TEXT NOT NULL, hash TEXT NOT NULL,
  victoires INT NOT NULL DEFAULT 0, eliminations INT NOT NULL DEFAULT 0, morts INT NOT NULL DEFAULT 0, parties INT NOT NULL DEFAULT 0, cree TIMESTAMPTZ DEFAULT now());
CREATE TABLE IF NOT EXISTS sessions (token TEXT PRIMARY KEY, joueur INT REFERENCES joueurs(id) ON DELETE CASCADE);
CREATE TABLE IF NOT EXISTS manches (id SERIAL PRIMARY KEY, t TIMESTAMPTZ DEFAULT now(), gagnant TEXT, joueurs INT, hote TEXT);
CREATE TABLE IF NOT EXISTS demarrages (t TIMESTAMPTZ DEFAULT now(), hote TEXT);`)
		if err == nil {
			break
		}
		log.Printf("attente de PostgreSQL : %v", err)
		time.Sleep(2 * time.Second)
	}
	q("INSERT INTO demarrages(hote) VALUES (" + lit(hostname()) + ")")
	log.Printf("base prête")
}

// Fin de manche : tout est écrit en une seule transaction
func enregistrer(parts []*Joueur, gagnant string) {
	var b strings.Builder
	b.WriteString("BEGIN;")
	for _, j := range parts {
		v, m := 0, 0
		if j.Pseudo == gagnant {
			v = 1
		}
		if j.mort {
			m = 1
		}
		fmt.Fprintf(&b, "UPDATE joueurs SET parties=parties+1, victoires=victoires+%d, eliminations=eliminations+%d, morts=morts+%d WHERE id=%d;", v, j.Kills, m, j.ID)
	}
	fmt.Fprintf(&b, "INSERT INTO manches(gagnant, joueurs, hote) VALUES (%s, %d, %s);COMMIT;", lit(gagnant), len(parts), lit(hostname()))
	for i := 0; i < 5; i++ {
		if _, err := q(b.String()); err == nil {
			return
		} else {
			log.Printf("enregistrement de la manche : %v", err)
			q("ROLLBACK")
		}
		time.Sleep(time.Second)
	}
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func body(r *http.Request) map[string]any {
	m := map[string]any{}
	json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&m)
	return m
}

func str(m map[string]any, k string) string { s, _ := m[k].(string); return s }

func joueur(r *http.Request) (string, string) {
	c, err := r.Cookie("session")
	if err != nil || !hexRe.MatchString(c.Value) {
		return "", ""
	}
	rows, err := q("SELECT j.id, j.pseudo FROM sessions s JOIN joueurs j ON j.id=s.joueur WHERE s.token=" + lit(c.Value))
	if err != nil || len(rows) == 0 {
		return "", ""
	}
	return rows[0][0], rows[0][1]
}

func ouvrirSession(w http.ResponseWriter, id string) {
	tok := randHex(24)
	q("INSERT INTO sessions(token, joueur) VALUES (" + lit(tok) + "," + id + ")")
	http.SetCookie(w, &http.Cookie{Name: "session", Value: tok, Path: "/", HttpOnly: true, MaxAge: 7 * 86400, SameSite: http.SameSiteLaxMode})
}

func boucle() {
	t := time.NewTicker(TICK)
	for now := range t.C {
		partie.mu.Lock()
		partie.tick(now)
		msg, _ := json.Marshal(partie.vue(now))
		for ch := range partie.abonnes {
			select {
			case ch <- msg:
			default:
			}
		}
		partie.mu.Unlock()
	}
}

func main() {
	groupe := env("GROUPE", "?")
	go initDB()
	partie.surFin = enregistrer
	go boucle()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, strings.ReplaceAll(page, "__GROUPE__", groupe))
	})

	http.HandleFunc("/api/inscription", func(w http.ResponseWriter, r *http.Request) {
		m := body(r)
		ps, pw := strings.TrimSpace(str(m, "pseudo")), str(m, "motdepasse")
		if !pseudoRe.MatchString(ps) {
			reply(w, 400, map[string]string{"err": "Pseudo : 2 à 20 caractères (lettres, chiffres, . _ -)"})
			return
		}
		if len(pw) < 4 {
			reply(w, 400, map[string]string{"err": "Mot de passe : 4 caractères minimum"})
			return
		}
		sel := randHex(16)
		rows, err := q("INSERT INTO joueurs(pseudo, sel, hash) VALUES (" + lit(ps) + "," + lit(sel) + "," + lit(hashPw(sel, pw)) + ") ON CONFLICT (pseudo) DO NOTHING RETURNING id")
		if err != nil {
			reply(w, 503, map[string]string{"err": "Base de données indisponible"})
			return
		}
		if len(rows) == 0 {
			reply(w, 409, map[string]string{"err": "Ce pseudo est déjà pris"})
			return
		}
		ouvrirSession(w, rows[0][0])
		reply(w, 200, map[string]string{"pseudo": ps})
	})

	http.HandleFunc("/api/connexion", func(w http.ResponseWriter, r *http.Request) {
		m := body(r)
		ps, pw := strings.TrimSpace(str(m, "pseudo")), str(m, "motdepasse")
		if !pseudoRe.MatchString(ps) {
			reply(w, 400, map[string]string{"err": "Pseudo invalide"})
			return
		}
		rows, err := q("SELECT id, sel, hash FROM joueurs WHERE pseudo=" + lit(ps))
		if err != nil {
			reply(w, 503, map[string]string{"err": "Base de données indisponible"})
			return
		}
		if len(rows) == 0 || hashPw(rows[0][1], pw) != rows[0][2] {
			reply(w, 401, map[string]string{"err": "Pseudo ou mot de passe incorrect"})
			return
		}
		ouvrirSession(w, rows[0][0])
		reply(w, 200, map[string]string{"pseudo": ps})
	})

	http.HandleFunc("/api/deconnexion", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("session"); err == nil && hexRe.MatchString(c.Value) {
			q("DELETE FROM sessions WHERE token=" + lit(c.Value))
		}
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1})
		reply(w, 200, map[string]string{})
	})

	// Flux temps réel (Server-Sent Events) : l'état de la partie 20 fois par seconde
	http.HandleFunc("/api/flux", func(w http.ResponseWriter, r *http.Request) {
		id, ps := joueur(r)
		if ps == "" {
			http.Error(w, "non connecté", 401)
			return
		}
		fl, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "flux non supporté", 500)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Accel-Buffering", "no")
		nid, _ := strconv.Atoi(id)
		ch := make(chan []byte, 4)
		partie.Arrivee(ps, nid)
		partie.mu.Lock()
		partie.abonnes[ch] = true
		partie.mu.Unlock()
		defer func() {
			partie.mu.Lock()
			delete(partie.abonnes, ch)
			partie.mu.Unlock()
			partie.Depart(ps)
		}()
		for {
			select {
			case <-r.Context().Done():
				return
			case msg := <-ch:
				if _, err := fmt.Fprintf(w, "data: %s\n\n", msg); err != nil {
					return
				}
				fl.Flush()
			}
		}
	})

	http.HandleFunc("/api/action", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			reply(w, 405, nil)
			return
		}
		_, ps := joueur(r)
		if ps == "" {
			reply(w, 401, map[string]string{"err": "non connecté"})
			return
		}
		m := body(r)
		b, _ := m["bombe"].(bool)
		partie.Action(ps, str(m, "dir"), b)
		w.WriteHeader(204)
	})

	http.HandleFunc("/api/etat", func(w http.ResponseWriter, r *http.Request) {
		_, moi := joueur(r)
		out := map[string]any{"groupe": groupe, "hote": hostname(), "uptime": int(time.Since(started).Seconds()), "moi": moi, "base": true}
		rows, err := q("SELECT pseudo, victoires, eliminations, morts, parties FROM joueurs ORDER BY victoires DESC, eliminations DESC, pseudo LIMIT 15")
		if err != nil {
			out["base"] = false
			reply(w, 200, out)
			return
		}
		cl := []map[string]any{}
		for _, r := range rows {
			v, _ := strconv.Atoi(r[1])
			e, _ := strconv.Atoi(r[2])
			m, _ := strconv.Atoi(r[3])
			p, _ := strconv.Atoi(r[4])
			cl = append(cl, map[string]any{"pseudo": r[0], "v": v, "e": e, "m": m, "p": p})
		}
		out["classement"] = cl
		if t, err := q("SELECT COUNT(*) FROM manches"); err == nil && len(t) > 0 {
			out["manches"] = t[0][0]
		}
		if h, err := q("SELECT to_char(t AT TIME ZONE 'Europe/Paris','DD/MM HH24:MI:SS'), COALESCE(NULLIF(gagnant,''),'égalité') FROM manches ORDER BY id DESC LIMIT 5"); err == nil {
			hs := []map[string]string{}
			for _, x := range h {
				hs = append(hs, map[string]string{"t": x[0], "g": x[1]})
			}
			out["dernieres"] = hs
		}
		if h, err := q("SELECT to_char(t AT TIME ZONE 'Europe/Paris','DD/MM HH24:MI:SS'), hote FROM demarrages ORDER BY t DESC LIMIT 6"); err == nil {
			hs := []map[string]string{}
			for _, x := range h {
				hs = append(hs, map[string]string{"t": x[0], "hote": x[1]})
			}
			out["demarrages"] = hs
		}
		reply(w, 200, out)
	})

	addr := ":" + env("PORT", "8080")
	log.Printf("Bomber CESI — groupe %s — écoute sur %s", groupe, addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
