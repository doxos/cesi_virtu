package main

// Client PostgreSQL minimal (protocole simple, auth trust/md5/SCRAM-SHA-256), sans dépendance.
import (
	"bufio"
	"crypto/hmac"
	"crypto/md5"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

type PG struct {
	c net.Conn
	r *bufio.Reader
}

func (p *PG) send(t byte, body []byte) error {
	buf := make([]byte, 0, len(body)+5)
	if t != 0 {
		buf = append(buf, t)
	}
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(body)+4))
	buf = append(buf, body...)
	_, err := p.c.Write(buf)
	return err
}

func (p *PG) recv() (byte, []byte, error) {
	h := make([]byte, 5)
	if _, err := io.ReadFull(p.r, h); err != nil {
		return 0, nil, err
	}
	n := int(binary.BigEndian.Uint32(h[1:])) - 4
	b := make([]byte, n)
	if _, err := io.ReadFull(p.r, b); err != nil {
		return 0, nil, err
	}
	return h[0], b, nil
}

func pgErr(b []byte) error {
	var msg, code string
	for _, f := range strings.Split(string(b), "\x00") {
		if len(f) > 1 && f[0] == 'M' {
			msg = f[1:]
		}
		if len(f) > 1 && f[0] == 'C' {
			code = f[1:]
		}
	}
	return fmt.Errorf("postgres %s: %s", code, msg)
}

func Connect(addr, user, pass, db string) (*PG, error) {
	c, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, err
	}
	p := &PG{c: c, r: bufio.NewReader(c)}
	body := binary.BigEndian.AppendUint32(nil, 196608)
	for _, kv := range [][2]string{{"user", user}, {"database", db}} {
		body = append(body, kv[0]+"\x00"+kv[1]+"\x00"...)
	}
	body = append(body, 0)
	if err := p.send(0, body); err != nil {
		return nil, err
	}
	var clientFirstBare, nonce string
	var serverKeyMsg string
	for {
		t, b, err := p.recv()
		if err != nil {
			c.Close()
			return nil, err
		}
		switch t {
		case 'E':
			c.Close()
			return nil, pgErr(b)
		case 'Z':
			return p, nil
		case 'R':
			code := binary.BigEndian.Uint32(b[:4])
			switch code {
			case 0, 12: // OK / SASL final
			case 3: // mot de passe en clair
				p.send('p', []byte(pass+"\x00"))
			case 5: // md5
				h1 := md5.Sum([]byte(pass + user))
				h2 := md5.Sum(append([]byte(hex.EncodeToString(h1[:])), b[4:8]...))
				p.send('p', []byte("md5"+hex.EncodeToString(h2[:])+"\x00"))
			case 10: // SASL
				nb := make([]byte, 18)
				rand.Read(nb)
				nonce = base64.StdEncoding.EncodeToString(nb)
				clientFirstBare = "n=,r=" + nonce
				msg := "n,," + clientFirstBare
				out := append([]byte("SCRAM-SHA-256\x00"), binary.BigEndian.AppendUint32(nil, uint32(len(msg)))...)
				out = append(out, msg...)
				p.send('p', out)
			case 11: // SASL continue
				serverFirst := string(b[4:])
				var rn, salt string
				iter := 0
				for _, part := range strings.Split(serverFirst, ",") {
					switch {
					case strings.HasPrefix(part, "r="):
						rn = part[2:]
					case strings.HasPrefix(part, "s="):
						salt = part[2:]
					case strings.HasPrefix(part, "i="):
						iter, _ = strconv.Atoi(part[2:])
					}
				}
				if !strings.HasPrefix(rn, nonce) {
					c.Close()
					return nil, errors.New("scram: nonce invalide")
				}
				s, _ := base64.StdEncoding.DecodeString(salt)
				salted, _ := pbkdf2.Key(sha256.New, pass, s, iter, 32)
				mac := func(k []byte, m string) []byte { h := hmac.New(sha256.New, k); h.Write([]byte(m)); return h.Sum(nil) }
				clientKey := mac(salted, "Client Key")
				stored := sha256.Sum256(clientKey)
				withoutProof := "c=biws,r=" + rn
				authMsg := clientFirstBare + "," + serverFirst + "," + withoutProof
				sig := mac(stored[:], authMsg)
				proof := make([]byte, len(clientKey))
				for i := range clientKey {
					proof[i] = clientKey[i] ^ sig[i]
				}
				serverKeyMsg = authMsg
				_ = serverKeyMsg
				p.send('p', []byte(withoutProof+",p="+base64.StdEncoding.EncodeToString(proof)))
			default:
				c.Close()
				return nil, fmt.Errorf("méthode d'authentification %d non gérée", code)
			}
		}
	}
}

// Query exécute une requête simple et renvoie les lignes (texte).
func (p *PG) Query(sql string) ([][]string, error) {
	p.c.SetDeadline(time.Now().Add(10 * time.Second))
	defer p.c.SetDeadline(time.Time{})
	if err := p.send('Q', []byte(sql+"\x00")); err != nil {
		return nil, err
	}
	var rows [][]string
	var qerr error
	for {
		t, b, err := p.recv()
		if err != nil {
			return nil, err
		}
		switch t {
		case 'D':
			n := int(binary.BigEndian.Uint16(b[:2]))
			off := 2
			row := make([]string, n)
			for i := 0; i < n; i++ {
				l := int(int32(binary.BigEndian.Uint32(b[off:])))
				off += 4
				if l >= 0 {
					row[i] = string(b[off : off+l])
					off += l
				}
			}
			rows = append(rows, row)
		case 'E':
			qerr = pgErr(b)
		case 'Z':
			return rows, qerr
		}
	}
}

func (p *PG) Close() { p.send('X', nil); p.c.Close() }
