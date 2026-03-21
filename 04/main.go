package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	_ "chalange-04-api/docs"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

type Livro struct {
	Id     int    `json:"id"`
	Titulo string `json:"titulo"`
	Autor  string `json:"autor"`
}

var livros []Livro = []Livro{
	{Id: 1, Titulo: "O senhor dos Anéis", Autor: "J.R.R. Tolkien"},
}

// @title API de Livraria
// @version 1.0
// @description Esta é uma API simples para gerenciar livros.
// @host localhost:8080
// @BasePath
func main() {
	r := mux.NewRouter()
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// GET - Listar livros
	r.HandleFunc("/livros", getLivros).Methods("GET")

	// GET - Busca um livro pelo Id
	r.HandleFunc("/livros/{id}", getLivrosPorId).Methods("GET")

	// 2. POST - Criar um novo livro
	r.HandleFunc("/livros", createLivro).Methods("POST")

	// 3. PUT - Atualizar um livro existente (usando ID)
	r.HandleFunc("/livros/{id}", updateLivro).Methods("PUT")

	// 4. DELETE - Remover um livro
	r.HandleFunc("/livros/{id}", deleteLivro).Methods("DELETE")

	fmt.Println("API Livraria iniciada na port 8080...")
	http.ListenAndServe(":8080", r)
}

// getLivros godoc
// @Summary Listar livros
// @Description Retorna uma lista de todos os livros na memória
// @Tags livros
// @Success 200 {array} Livro
// @Router /livros [get]
func getLivros(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(livros)
}

// getLivrosPorId godoc
// @Summary Busca um livro pelo Id
// @Description Retorna um livro encontrado na lista de livros
// @Tags livros
// @Param id path int true "ID do Livro"
// @Success 200 {object} Livro
// @Router /livros/{id} [get]
func getLivrosPorId(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	index := slices.IndexFunc(livros, func(l Livro) bool {
		return l.Id == id
	})

	if index == -1 {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(livros[index])
}

// createLivro godoc
// @Summary Criar um novo livro
// @Description Adiciona um novo livro à lista em memória
// @Tags livros
// @Accept  json
// @Produce  json
// @Param livro body Livro true "Dados do Livro"
// @Success 201 {object} Livro
// @Router /livros [post]
func createLivro(w http.ResponseWriter, r *http.Request) {
	var novoLivro Livro
	_ = json.NewDecoder(r.Body).Decode(&novoLivro)
	novoLivro.Id = len(livros) + 1 // Gerando um ID simples
	livros = append(livros, novoLivro)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(novoLivro)
}

// updateLivro godoc
// @Summary Atualizar um livro
// @Description Atualiza os dados de um livro existente pelo ID
// @Tags livros
// @Accept  json
// @Produce  json
// @Param id path int true "ID do Livro"
// @Param livro body Livro true "Novos dados do Livro"
// @Success 200 {object} Livro
// @Router /livros/{id} [put]
func updateLivro(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	for index, item := range livros {
		if item.Id == id {
			// Remove o antigo e adiciona o novo atualizado
			livros = append(livros[:index], livros[index+1:]...)
			var livroAtualizado Livro
			_ = json.NewDecoder(r.Body).Decode(&livroAtualizado)
			livroAtualizado.Id = id
			livros = append(livros, livroAtualizado)
			json.NewEncoder(w).Encode(livroAtualizado)
			return
		}
	}
}

// deleteLivro godoc
// @Summary Remover um livro
// @Description Remove um livro da memória usando o ID
// @Tags livros
// @Param id path int true "ID do Livro"
// @Success 204 "No Content"
// @Router /livros/{id} [delete]
func deleteLivro(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	for index, item := range livros {
		if item.Id == id {
			livros = append(livros[:index], livros[index+1:]...)
			break
		}
	}
	w.WriteHeader(http.StatusNoContent)
}
