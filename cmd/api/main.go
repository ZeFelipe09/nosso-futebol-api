package main

import (
	"log"
	"net/http" // Este é o pacote padrão 'http'

	// Renomeamos nosso pacote para 'http_handler' para evitar conflito
	http_handler "github.com/ZeFelipe09/nosso-futebol-api/internal/handler/http"

	"github.com/ZeFelipe09/nosso-futebol-api/internal/repository/thesportsdb" // <-- Nova linha

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	// Carrega variáveis de ambiente de um arquivo .env (ótimo para desenvolvimento)
	// Podemos manter isso para futuras configurações, como senhas de banco de dados.
	err := godotenv.Load()
	if err != nil {
		log.Println("Aviso: arquivo .env não encontrado, usando variáveis de ambiente do sistema.")
	}

	// --- INJEÇÃO DE DEPENDÊNCIA ACONTECE AQUI ---
	dataProvider := thesportsdb.NewRepository("123") // <-- Nova linha, usando a chave pública

	// 2. Criamos o handler, injetando o novo repositório.
	//    Note que NADA MUDA AQUI, pois o handler espera a INTERFACE, não a implementação.
	partidaHandler := http_handler.NewPartidaHandler(dataProvider)
	// ---------------------------------------------

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// O roteamento também não muda nada.
	r.Get("/v1/partidas", partidaHandler.GetPartidasDoDia)

	log.Println("Servidor iniciado na porta :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Erro ao iniciar o servidor: %s", err)
	}
}
