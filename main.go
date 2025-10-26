package main

import (
	"html/template"
	"net/http"
	"strconv"
	"sync"
)

const (
	rows = 6
	cols = 7
)

type Game struct {
	Grid   [rows][cols]int
	Player int
	Winner int
	Draw   bool
	sync.Mutex
}

var game = &Game{Player: 1}

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/play", handlePlay)
	http.HandleFunc("/reset", handleReset)

	println("✅ Serveur lancé sur http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	game.Lock()
	defer game.Unlock()
	tmpl.Execute(w, game)
}

func handlePlay(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || game.Winner != 0 || game.Draw {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	colStr := r.FormValue("col")
	col, err := strconv.Atoi(colStr)
	if err != nil || col < 0 || col >= cols {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	game.Lock()
	defer game.Unlock()

	for i := rows - 1; i >= 0; i-- {
		if game.Grid[i][col] == 0 {
			game.Grid[i][col] = game.Player
			if checkWin(game.Grid, game.Player) {
				game.Winner = game.Player
			} else if isFull(game.Grid) {
				game.Draw = true
			} else {
				if game.Player == 1 {
					game.Player = 2
				} else {
					game.Player = 1
				}
			}
			break
		}
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func handleReset(w http.ResponseWriter, r *http.Request) {
	game.Lock()
	defer game.Unlock()
	game = &Game{Player: 1}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func checkWin(grid [rows][cols]int, p int) bool {
	// horizontale
	for r := 0; r < rows; r++ {
		for c := 0; c <= cols-4; c++ {
			if grid[r][c] == p && grid[r][c+1] == p && grid[r][c+2] == p && grid[r][c+3] == p {
				return true
			}
		}
	}
	// verticale
	for c := 0; c < cols; c++ {
		for r := 0; r <= rows-4; r++ {
			if grid[r][c] == p && grid[r+1][c] == p && grid[r+2][c] == p && grid[r+3][c] == p {
				return true
			}
		}
	}
	// diagonale ↘
	for r := 0; r <= rows-4; r++ {
		for c := 0; c <= cols-4; c++ {
			if grid[r][c] == p && grid[r+1][c+1] == p && grid[r+2][c+2] == p && grid[r+3][c+3] == p {
				return true
			}
		}
	}
	// diagonale ↗
	for r := 3; r < rows; r++ {
		for c := 0; c <= cols-4; c++ {
			if grid[r][c] == p && grid[r-1][c+1] == p && grid[r-2][c+2] == p && grid[r-3][c+3] == p {
				return true
			}
		}
	}
	return false
}

func isFull(grid [rows][cols]int) bool {
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == 0 {
				return false
			}
		}
	}
	return true
}