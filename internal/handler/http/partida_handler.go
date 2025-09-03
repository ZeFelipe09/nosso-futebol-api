package http

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/ZeFelipe09/nosso-futebol-api/internal/domain"
)

type PartidaHandler struct {
	dataProvider domain.FutebolDataProvider // Depende da INTERFACE, não da implementação!
}

func NewPartidaHandler(dp domain.FutebolDataProvider) *PartidaHandler {
	return &PartidaHandler{
		dataProvider: dp,
	}
}

// GetPartidasDoDia busca as partidas do Brasileirão para a data atual.
func (h *PartidaHandler) GetPartidasDoDia(w http.ResponseWriter, r *http.Request) {
	// Agora usamos nosso slug de domínio, que é muito mais claro
	const slugDaLiga = domain.BrasileiraoSerieB

	today := time.Now()

	// A chamada agora passa o slug, não um número mágico
	partidas, err := h.dataProvider.BuscarPartidas(r.Context(), today, slugDaLiga)
	if err != nil {
		// No futuro, poderíamos checar o tipo de erro e retornar um status code melhor
		http.Error(w, "Falha ao buscar partidas", http.StatusInternalServerError)
		log.Printf("Erro ao buscar partidas: %v", err) // Logamos o erro para depuração
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(partidas)
}
