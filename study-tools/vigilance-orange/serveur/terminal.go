package main

import (
	"encoding/base64"
	"os"
	"os/exec"
	"sync"

	"github.com/creack/pty"
)

// Terminal : un vrai bash, dans un vrai pseudo-terminal.
type Terminal struct {
	id    string
	f     *os.File
	c     *exec.Cmd
	mu    sync.Mutex
	passe []byte
	total int64 // octets émis depuis l'ouverture, pour recoller sans doublon
}

func (j *Jeu) terminal(id string, cols, rows int) *Terminal {
	if id == "" {
		id = "1"
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	t := j.terms[id]
	if t == nil {
		if cols < 20 {
			cols, rows = 110, 30
		}
		c := exec.Command("/bin/bash", "--noprofile", "--rcfile", j.maison+"/.bashrc", "-i")
		c.Env = j.env()
		c.Dir = j.dossierCourant()
		f, err := pty.StartWithSize(c, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
		if err != nil {
			return &Terminal{id: id}
		}
		t = &Terminal{id: id, f: f, c: c}
		j.terms[id] = t
		go func() {
			b := make([]byte, 16384)
			for {
				n, err := f.Read(b)
				if n > 0 {
					t.mu.Lock()
					t.passe = append(t.passe, b[:n]...)
					if len(t.passe) > 300000 {
						t.passe = t.passe[len(t.passe)-200000:]
					}
					t.total += int64(n)
					j.diffuse("terminal", map[string]any{"id": id, "n": t.total, "b": base64.StdEncoding.EncodeToString(b[:n])})
					t.mu.Unlock()
				}
				if err != nil {
					break
				}
			}
			c.Wait()
			j.mu.Lock()
			if j.terms[id] == t {
				delete(j.terms, id)
			}
			j.mu.Unlock()
			j.diffuse("terminal-fin", id)
		}()
	} else if cols >= 20 && rows >= 4 && t.f != nil {
		pty.Setsize(t.f, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
	}
	return t
}

func (t *Terminal) ecrit(s string) {
	if t.f != nil {
		t.f.WriteString(s)
	}
}

func (t *Terminal) relit() (string, int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return base64.StdEncoding.EncodeToString(t.passe), t.total
}

func (j *Jeu) fermeTerminal(id string) {
	j.mu.Lock()
	t := j.terms[id]
	delete(j.terms, id)
	j.mu.Unlock()
	if t != nil && t.c != nil && t.c.Process != nil {
		t.c.Process.Kill()
		t.f.Close()
	}
}
