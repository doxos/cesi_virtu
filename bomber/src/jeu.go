package main

// Moteur du jeu : grille 15x13, manches de 2 à 6 joueurs, état autoritaire côté serveur.
import (
	"math/rand"
	"sync"
	"time"
)

const (
	LARG     = 15
	HAUT     = 13
	TICK     = 50 * time.Millisecond
	PAS      = 140 * time.Millisecond // délai entre deux déplacements
	MECHE    = 2500 * time.Millisecond
	FLAMME   = 500 * time.Millisecond
	MAXJ     = 6
	COMPTE   = 5 // secondes avant le début d'une manche
	FIN      = 5 // secondes d'affichage du vainqueur
	CHANCEPU = 30 // % de bonus dans une caisse détruite
)

type Joueur struct {
	ID       int    `json:"-"`
	Pseudo   string `json:"p"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Vivant   bool   `json:"a"`
	Couleur  int    `json:"c"`
	Kills    int    `json:"k"`
	MaxB     int    `json:"b"`
	Portee   int    `json:"r"`
	posees   int
	dernier  time.Time
	mort     bool
	enManche bool
}

type Bombe struct {
	X, Y, Portee int
	Proprio      string
	Explose      time.Time
}

type Flamme struct {
	X, Y  int
	Fin   time.Time
	Proprio string
}

type Partie struct {
	mu        sync.Mutex
	etat      string // attente, compte, jeu, fin
	grille    [HAUT][LARG]byte
	joueurs   map[string]*Joueur // pseudo -> joueur de la manche
	presents  map[string]int     // pseudo -> nb de connexions ouvertes
	ids       map[string]int
	bombes    []*Bombe
	flammes   []*Flamme
	chrono    time.Time
	gagnant   string
	manche    int
	surFin    func(participants []*Joueur, gagnant string)
	abonnes   map[chan []byte]bool
}

var departs = [][2]int{{1, 1}, {13, 11}, {13, 1}, {1, 11}, {7, 1}, {7, 11}}

func NouvellePartie() *Partie {
	return &Partie{etat: "attente", joueurs: map[string]*Joueur{}, presents: map[string]int{}, ids: map[string]int{}, abonnes: map[chan []byte]bool{}}
}

func (p *Partie) genererGrille() {
	for y := 0; y < HAUT; y++ {
		for x := 0; x < LARG; x++ {
			switch {
			case x == 0 || y == 0 || x == LARG-1 || y == HAUT-1 || (x%2 == 0 && y%2 == 0):
				p.grille[y][x] = '#'
			case rand.Intn(100) < 65:
				p.grille[y][x] = '+'
			default:
				p.grille[y][x] = '.'
			}
		}
	}
	for _, d := range departs {
		for _, o := range [][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, y := d[0]+o[0], d[1]+o[1]
			if p.grille[y][x] != '#' {
				p.grille[y][x] = '.'
			}
		}
	}
}

// Arrivee / Depart : suivi des joueurs connectés (flux ouvert)
func (p *Partie) Arrivee(pseudo string, id int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.presents[pseudo]++
	p.ids[pseudo] = id
}

func (p *Partie) Depart(pseudo string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.presents[pseudo]--
	if p.presents[pseudo] <= 0 {
		delete(p.presents, pseudo)
	}
}

func (p *Partie) demarrer() {
	p.genererGrille()
	p.joueurs = map[string]*Joueur{}
	p.bombes, p.flammes = nil, nil
	i := 0
	for ps := range p.presents {
		if i >= MAXJ {
			break
		}
		d := departs[i]
		p.joueurs[ps] = &Joueur{ID: p.ids[ps], Pseudo: ps, X: d[0], Y: d[1], Vivant: true, Couleur: i, MaxB: 1, Portee: 2, enManche: true}
		i++
	}
	p.etat = "jeu"
	p.manche++
}

func (p *Partie) libre(x, y int, j *Joueur) bool {
	if x < 0 || y < 0 || x >= LARG || y >= HAUT {
		return false
	}
	c := p.grille[y][x]
	if c == '#' || c == '+' {
		return false
	}
	for _, b := range p.bombes {
		if b.X == x && b.Y == y && !(j.X == x && j.Y == y) {
			return false
		}
	}
	return true
}

// Action d'un joueur : direction (haut/bas/gauche/droite) ou bombe
func (p *Partie) Action(pseudo, dir string, bombe bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	j := p.joueurs[pseudo]
	if p.etat != "jeu" || j == nil || !j.Vivant {
		return
	}
	if bombe && j.posees < j.MaxB {
		for _, b := range p.bombes {
			if b.X == j.X && b.Y == j.Y {
				return
			}
		}
		p.bombes = append(p.bombes, &Bombe{X: j.X, Y: j.Y, Portee: j.Portee, Proprio: pseudo, Explose: time.Now().Add(MECHE)})
		j.posees++
		return
	}
	if dir == "" || time.Since(j.dernier) < PAS {
		return
	}
	dx, dy := 0, 0
	switch dir {
	case "haut":
		dy = -1
	case "bas":
		dy = 1
	case "gauche":
		dx = -1
	case "droite":
		dx = 1
	default:
		return
	}
	nx, ny := j.X+dx, j.Y+dy
	if !p.libre(nx, ny, &Joueur{X: -1, Y: -1}) {
		return
	}
	j.X, j.Y, j.dernier = nx, ny, time.Now()
	switch p.grille[ny][nx] {
	case 'b':
		j.MaxB++
		p.grille[ny][nx] = '.'
	case 'r':
		j.Portee++
		p.grille[ny][nx] = '.'
	}
}

func (p *Partie) exploser(b *Bombe, now time.Time) {
	if j := p.joueurs[b.Proprio]; j != nil && j.posees > 0 {
		j.posees--
	}
	add := func(x, y int) { p.flammes = append(p.flammes, &Flamme{X: x, Y: y, Fin: now.Add(FLAMME), Proprio: b.Proprio}) }
	add(b.X, b.Y)
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		for k := 1; k <= b.Portee; k++ {
			x, y := b.X+d[0]*k, b.Y+d[1]*k
			c := p.grille[y][x]
			if c == '#' {
				break
			}
			add(x, y)
			if c == '+' {
				p.grille[y][x] = '.'
				if r := rand.Intn(100); r < CHANCEPU {
					p.grille[y][x] = "br"[r%2]
				}
				break
			}
			if c == 'b' || c == 'r' {
				p.grille[y][x] = '.'
			}
			for _, o := range p.bombes {
				if o.X == x && o.Y == y && o.Explose.After(now) {
					o.Explose = now // réaction en chaîne
				}
			}
		}
	}
}

func (p *Partie) tick(now time.Time) {
	switch p.etat {
	case "attente":
		if len(p.presents) >= 2 {
			p.etat, p.chrono = "compte", now.Add(COMPTE*time.Second)
		}
	case "compte":
		if len(p.presents) < 2 {
			p.etat = "attente"
		} else if now.After(p.chrono) {
			p.demarrer()
		}
	case "jeu":
		for changed := true; changed; {
			changed = false
			reste := p.bombes[:0]
			var aExploser []*Bombe
			for _, b := range p.bombes {
				if !now.Before(b.Explose) {
					aExploser = append(aExploser, b)
				} else {
					reste = append(reste, b)
				}
			}
			p.bombes = reste
			for _, b := range aExploser {
				p.exploser(b, now)
				changed = true
			}
		}
		vf := p.flammes[:0]
		for _, f := range p.flammes {
			if now.Before(f.Fin) {
				vf = append(vf, f)
				for _, j := range p.joueurs {
					if j.Vivant && j.X == f.X && j.Y == f.Y {
						j.Vivant, j.mort = false, true
						if k := p.joueurs[f.Proprio]; k != nil && k != j {
							k.Kills++
						}
					}
				}
			}
		}
		p.flammes = vf
		vivants := []*Joueur{}
		for _, j := range p.joueurs {
			if j.Vivant {
				vivants = append(vivants, j)
			}
		}
		if len(vivants) <= 1 && len(p.joueurs) >= 1 {
			p.gagnant = ""
			if len(vivants) == 1 {
				p.gagnant = vivants[0].Pseudo
			}
			p.etat, p.chrono = "fin", now.Add(FIN*time.Second)
			parts := []*Joueur{}
			for _, j := range p.joueurs {
				parts = append(parts, j)
			}
			if p.surFin != nil {
				go p.surFin(parts, p.gagnant)
			}
		}
	case "fin":
		if now.After(p.chrono) {
			p.etat = "attente"
			p.joueurs = map[string]*Joueur{}
			p.bombes, p.flammes = nil, nil
		}
	}
}

type Vue struct {
	Etat    string    `json:"etat"`
	Grille  string    `json:"g"`
	Joueurs []*Joueur `json:"j"`
	Bombes  [][3]int  `json:"b"`
	Flammes [][2]int  `json:"f"`
	Compte  int       `json:"n"`
	Gagnant string    `json:"w"`
	Presents []string `json:"pr"`
	Manche  int       `json:"m"`
}

func (p *Partie) vue(now time.Time) Vue {
	v := Vue{Etat: p.etat, Gagnant: p.gagnant, Manche: p.manche}
	g := make([]byte, 0, LARG*HAUT)
	for y := 0; y < HAUT; y++ {
		g = append(g, p.grille[y][:]...)
	}
	v.Grille = string(g)
	for _, j := range p.joueurs {
		v.Joueurs = append(v.Joueurs, j)
	}
	for _, b := range p.bombes {
		v.Bombes = append(v.Bombes, [3]int{b.X, b.Y, int(b.Explose.Sub(now).Milliseconds())})
	}
	for _, f := range p.flammes {
		v.Flammes = append(v.Flammes, [2]int{f.X, f.Y})
	}
	if p.etat == "compte" || p.etat == "fin" {
		v.Compte = int(p.chrono.Sub(now).Seconds()) + 1
	}
	for ps := range p.presents {
		v.Presents = append(v.Presents, ps)
	}
	return v
}
