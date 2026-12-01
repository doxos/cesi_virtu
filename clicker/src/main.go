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
	mu      sync.Mutex
	conn    *PG
	started = time.Now()
	pseudoRe = regexp.MustCompile(`^[A-Za-z0-9_.-]{2,20}$`)
	hexRe    = regexp.MustCompile(`^[0-9a-f]{32,64}$`)
	lastClic sync.Map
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
			c, err := Connect(env("DB_HOST", "db")+":"+env("DB_PORT", "5432"), env("DB_USER", "clicker"), env("DB_PASSWORD", "clicker"), env("DB_NAME", "clicker"))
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
		_, err := q(`CREATE TABLE IF NOT EXISTS joueurs (id SERIAL PRIMARY KEY, pseudo TEXT UNIQUE NOT NULL, sel TEXT NOT NULL, hash TEXT NOT NULL, score BIGINT NOT NULL DEFAULT 0, cree TIMESTAMPTZ DEFAULT now(), dernier TIMESTAMPTZ);
CREATE TABLE IF NOT EXISTS sessions (token TEXT PRIMARY KEY, joueur INT REFERENCES joueurs(id) ON DELETE CASCADE);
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

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func body(r *http.Request) map[string]string {
	m := map[string]string{}
	json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&m)
	return m
}

func joueur(r *http.Request) (string, string) { // id, pseudo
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

func main() {
	groupe := env("GROUPE", "?")
	logo := env("LOGO_URL", "")
	go initDB()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		p := strings.ReplaceAll(page, "__GROUPE__", groupe)
		p = strings.ReplaceAll(p, "__LOGO__", strings.ReplaceAll(logo, `"`, ""))
		fmt.Fprint(w, p)
	})

	http.HandleFunc("/api/inscription", func(w http.ResponseWriter, r *http.Request) {
		m := body(r)
		ps, pw := strings.TrimSpace(m["pseudo"]), m["motdepasse"]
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
		ps, pw := strings.TrimSpace(m["pseudo"]), m["motdepasse"]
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

	http.HandleFunc("/api/clic", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			reply(w, 405, nil)
			return
		}
		id, _ := joueur(r)
		if id == "" {
			reply(w, 401, map[string]string{"err": "non connecté"})
			return
		}
		now := time.Now()
		if v, ok := lastClic.Load(id); ok && now.Sub(v.(time.Time)) < 50*time.Millisecond {
			reply(w, 429, map[string]string{"err": "trop rapide"})
			return
		}
		lastClic.Store(id, now)
		// chaque clic est validé (COMMIT) donc écrit sur disque avant la réponse
		rows, err := q("UPDATE joueurs SET score=score+1, dernier=now() WHERE id=" + id + " RETURNING score")
		if err != nil || len(rows) == 0 {
			reply(w, 503, map[string]string{"err": "Base de données indisponible"})
			return
		}
		reply(w, 200, map[string]string{"score": rows[0][0]})
	})

	http.HandleFunc("/api/etat", func(w http.ResponseWriter, r *http.Request) {
		_, moi := joueur(r)
		out := map[string]any{"groupe": groupe, "hote": hostname(), "uptime": int(time.Since(started).Seconds()), "moi": moi, "base": true}
		rows, err := q("SELECT pseudo, score FROM joueurs ORDER BY score DESC, pseudo LIMIT 15")
		if err != nil {
			out["base"] = false
			reply(w, 200, out)
			return
		}
		cl := []map[string]any{}
		for _, r := range rows {
			s, _ := strconv.ParseInt(r[1], 10, 64)
			cl = append(cl, map[string]any{"pseudo": r[0], "score": s})
		}
		out["classement"] = cl
		if t, err := q("SELECT COALESCE(SUM(score),0), COUNT(*) FROM joueurs"); err == nil && len(t) > 0 {
			out["total"], out["joueurs"] = t[0][0], t[0][1]
		}
		if moi != "" {
			if t, err := q("SELECT score, (SELECT COUNT(*)+1 FROM joueurs j2 WHERE j2.score > j.score) FROM joueurs j WHERE pseudo=" + lit(moi)); err == nil && len(t) > 0 {
				out["monscore"], out["monrang"] = t[0][0], t[0][1]
			}
		}
		if h, err := q("SELECT to_char(t AT TIME ZONE 'Europe/Paris','DD/MM HH24:MI:SS'), hote FROM demarrages ORDER BY t DESC LIMIT 8"); err == nil {
			hs := []map[string]string{}
			for _, x := range h {
				hs = append(hs, map[string]string{"t": x[0], "hote": x[1]})
			}
			out["demarrages"] = hs
		}
		reply(w, 200, out)
	})

	addr := ":" + env("PORT", "8080")
	log.Printf("Clicker CESI — groupe %s — écoute sur %s", groupe, addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
