package main

// CRIANDO ENDPOINTS HTTP

// func ola(w http.ResponseWriter, req *http.Request) {
// 	fmt.Fprintln(w, "Olá\n")
// }

// func cabecalhos(w http.ResponseWriter, req *http.Request) {
// 	for nome, cabecalhos := range req.Header {
// 		for _, c := range cabecalhos {
// 			fmt.Fprintf(w, "%v: %v\n", nome, c)
// 		}
// 	}
// }

// func main() {
// 	http.HandleFunc("/ola", ola)
// 	http.HandleFunc("/cabecalhos", cabecalhos)
// 	http.ListenAndServe(":8090", nil)
// }

// REQUISIÇÃO DE UMA PAGINA COM SCANNER E PRINT DE DADOS

// func main() {
// 	resp, err := http.Get("https://liturgia.cancaonova.com/pb/")
// 	if err != nil {
// 		panic(err)
// 	}
// 	defer resp.Body.Close()

// 	fmt.Println("O status é:", resp.Status)

// 	scanner := bufio.NewScanner(resp.Body)
// 	for i := 0; scanner.Scan() && i < 100; i++ {
// 		fmt.Println(scanner.Text())
// 	}

// 	if err := scanner.Err(); err != nil {
// 		panic(err)
// 	}
// }

// SERVIDOR ESTATICO -----------------

// func main() {
// 	fs := http.FileServer(http.Dir("./estatico"))
// 	http.Handle("/", fs)
// 	log.Print("listening on 3030...")
// 	err := http.ListenAndServe(":3030", nil)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// }

// CONSUMINDO JSON ----------------------

// type Social struct {
// 	Facebook  string `json: facebook`
// 	Instagram string `json: instagram`
// }

// type Usuario struct {
// 	Nome       string `json: nome`
// 	Telefone   string `json: telefone`
// 	RedeSocial Social `json: redeSocial`
// }

// type Usuarios struct {
// 	Usuarios []Usuario `json: usuarios`
// }

// func main() {
// 	jsonFile, err := os.Open("usuarios.json")
// 	if err != nil {
// 		fmt.Println("Erro:", err)
// 	}
// 	fmt.Println("Arquivo aberto com sucesso")
// 	defer jsonFile.Close()

// 	byteValue, _ := io.ReadAll(jsonFile)

// 	var usuarios Usuarios
// 	json.Unmarshal(byteValue, &usuarios)

// 	fmt.Println("------------------------------")
// 	for i := 0; i < len(usuarios.Usuarios); i++ {
// 		fmt.Println("Usuário: " + usuarios.Usuarios[i].Nome)
// 		fmt.Println("Telefone - " + usuarios.Usuarios[i].Telefone)
// 	}
// }

// CONSUMINDO API ----------------------

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

var apiUrl string = "https://pokeapi.co/api/v2/pokedex/kanto/"

type Response struct {
	Nome    string    `json:"name"`
	Pokemon []Pokemon `json:"pokemon_entries"`
}

type Pokemon struct {
	Numero  int            `json:"entry_number"`
	Especie PokemonSpecies `json:"pokemon_species"`
}

type PokemonSpecies struct {
	Nome string `json:"name"`
}

func main() {
	response, err := http.Get(apiUrl)
	if err != nil {
		fmt.Print(err.Error())
		os.Exit(1)
	}
	defer response.Body.Close()

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatal(err)
	}
	//fmt.Println(string(responseData))

	var responseObject Response
	json.Unmarshal(responseData, &responseObject)

	fmt.Println(responseObject.Nome)
	//fmt.Println(responseObject.Pokemon)

	for _, p := range responseObject.Pokemon {
		fmt.Println(p.Numero)
		fmt.Println(p.Especie.Nome)
	}

}
