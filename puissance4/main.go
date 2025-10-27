package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"sync"
)

const (
	rows = 6
	cols = 7
)

// Structure du jeu
type Game struct {
	Board         [rows][cols]int // 0 = vide, 1 = joueur1, 2 = joueur2
	CurrentPlayer int
	GameOver      bool
	Message       string
	mu            sync.Mutex
}

var (
	tmpl *template.Template
	game = NewGame()
)

// Initialise un nouveau jeu
func NewGame() *Game {
	return &Game{CurrentPlayer: 1}
}

func main() {
	var err error

	// Charge le template HTML
	tmpl, err = template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatalf("Erreur de template : %v", err)
	}

	// Routes HTTP
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/play", handlePlay)
	http.HandleFunc("/reset", handleReset)

	// Fichiers statiques (CSS)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	log.Println("Serveur lancé sur http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

// Page principale
func handleIndex(w http.ResponseWriter, r *http.Request) {
	game.mu.Lock()
	defer game.mu.Unlock()

	data := struct {
		Board         [rows][cols]int
		CurrentPlayer int
		GameOver      bool
		Message       string
	}{
		Board:         game.Board,
		CurrentPlayer: game.CurrentPlayer,
		GameOver:      game.GameOver,
		Message:       game.Message,
	}

	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Joue un coup
func handlePlay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	colStr := r.FormValue("col")
	col, err := strconv.Atoi(colStr)
	if err != nil || col < 0 || col >= cols {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	game.mu.Lock()
	defer game.mu.Unlock()

	if game.GameOver {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Trouve la première ligne vide dans la colonne
	for rIdx := rows - 1; rIdx >= 0; rIdx-- {
		if game.Board[rIdx][col] == 0 {
			game.Board[rIdx][col] = game.CurrentPlayer

			// Vérifie victoire
			if checkWin(game.Board, rIdx, col, game.CurrentPlayer) {
				game.GameOver = true
				game.Message = "🎉 Joueur " + strconv.Itoa(game.CurrentPlayer) + " a gagné !"
				break
			}

			// Vérifie égalité
			if isDraw(game.Board) {
				game.GameOver = true
				game.Message = "Match nul 🤝"
				break
			}

			// Change de joueur
			if game.CurrentPlayer == 1 {
				game.CurrentPlayer = 2
			} else {
				game.CurrentPlayer = 1
			}

			break
		}
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Réinitialise la partie
func handleReset(w http.ResponseWriter, r *http.Request) {
	game.mu.Lock()
	defer game.mu.Unlock()

	for i := range game.Board {
		for j := range game.Board[i] {
			game.Board[i][j] = 0
		}
	}

	game.CurrentPlayer = 1
	game.GameOver = false
	game.Message = ""

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Vérifie si le plateau est plein
func isDraw(b [rows][cols]int) bool {
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			if b[i][j] == 0 {
				return false
			}
		}
	}
	return true
}

// Vérifie si un joueur a aligné 4 pions
func checkWin(b [rows][cols]int, r0, c0, player int) bool {
	directions := [][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}}

	for _, d := range directions {
		count := 1

		// Avant
		r, c := r0+d[0], c0+d[1]
		for r >= 0 && r < rows && c >= 0 && c < cols && b[r][c] == player {
			count++
			r += d[0]
			c += d[1]
		}

		// Arrière
		r, c = r0-d[0], c0-d[1]
		for r >= 0 && r < rows && c >= 0 && c < cols && b[r][c] == player {
			count++
			r -= d[0]
			c -= d[1]
		}

		if count >= 4 {
			return true
		}
	}
	return false
}
