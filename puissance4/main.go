package main

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"sync"
)

const (
	Cols = 7
	Rows = 6
)

// Game structure
type Game struct {
	Board   [Rows][Cols]int
	Current int
	Winner  int // 0 = none, 1/2 = winner, 3 = draw
	mu      sync.Mutex
}

var (
	game *Game
	tpl  *template.Template
)

func init() {
	game = &Game{Current: 1}

	// Load templates
	var err error
	tpl, err = template.ParseFiles(filepath.Join("templates", "index.html"))
	if err != nil {
		log.Fatalf("Erreur lors du chargement du template : %v", err)
	}
}

func main() {
	mux := http.NewServeMux()

	// Routes
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/play", handlePlay)
	mux.HandleFunc("/reset", handleReset)

	// Fichiers statiques (CSS)
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	log.Println("Serveur démarré sur http://localhost:8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}

// Page principale
func handleIndex(w http.ResponseWriter, r *http.Request) {
	game.mu.Lock()
	data := struct {
		Board   [Rows][Cols]int
		Current int
		Winner  int
	}{
		Board:   game.Board,
		Current: game.Current,
		Winner:  game.Winner,
	}
	game.mu.Unlock()

	if err := tpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Gestion du clic sur une colonne
func handlePlay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	colStr := r.FormValue("col")
	col, err := strconv.Atoi(colStr)
	if err != nil || col < 0 || col >= Cols {
		http.Error(w, "Colonne invalide", http.StatusBadRequest)
		return
	}

	game.mu.Lock()
	defer game.mu.Unlock()

	if game.Winner != 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Placer le pion
	placed := false
	for row := Rows - 1; row >= 0; row-- {
		if game.Board[row][col] == 0 {
			game.Board[row][col] = game.Current
			placed = true

			if checkWin(game.Board, row, col, game.Current) {
				game.Winner = game.Current
			} else if checkDraw(game.Board) {
				game.Winner = 3
			} else {
				if game.Current == 1 {
					game.Current = 2
				} else {
					game.Current = 1
				}
			}
			break
		}
	}

	if !placed {
		log.Println("Colonne pleine, coup ignoré")
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Réinitialiser le jeu
func handleReset(w http.ResponseWriter, r *http.Request) {
	game.mu.Lock()
	defer game.mu.Unlock()
	game.Board = [Rows][Cols]int{}
	game.Current = 1
	game.Winner = 0
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Vérifie si la grille est pleine
func checkDraw(b [Rows][Cols]int) bool {
	for r := 0; r < Rows; r++ {
		for c := 0; c < Cols; c++ {
			if b[r][c] == 0 {
				return false
			}
		}
	}
	return true
}

// Vérifie une victoire
func checkWin(b [Rows][Cols]int, row, col, p int) bool {
	directions := [][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}}

	for _, d := range directions {
		dr, dc := d[0], d[1]
		count := 1

		// Vers l'avant
		r, c := row+dr, col+dc
		for r >= 0 && r < Rows && c >= 0 && c < Cols && b[r][c] == p {
			count++
			r += dr
			c += dc
		}

		// Vers l'arrière
		r, c = row-dr, col-dc
		for r >= 0 && r < Rows && c >= 0 && c < Cols && b[r][c] == p {
			count++
			r -= dr
			c -= dc
		}

		if count >= 4 {
			return true
		}
	}
	return false
}
