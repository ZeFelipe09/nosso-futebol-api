package thesportsdb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/ZeFelipe09/nosso-futebol-api/internal/domain"
)

// Adicione este "dicionário" de tradução no início do arquivo
var leagueSlugToName = map[string]string{
	domain.BrasileiraoSerieA: "Brazilian Serie A",
	domain.BrasileiraoSerieB: "Brazilian Serie B",
	domain.CopaDoBrasil:      "Brazilian Cup",
	domain.Libertadores:      "Copa Libertadores",
}

// apiResponse é a estrutura raiz da resposta da API.
type apiResponse struct {
	Events []event `json:"events"`
}

// event espelha a estrutura de um jogo na TheSportsDB.
type event struct {
	ID            string `json:"idEvent"`
	HomeTeam      string `json:"strHomeTeam"`
	AwayTeam      string `json:"strAwayTeam"`
	HomeScore     string `json:"intHomeScore"` // Vem como string, precisaremos converter
	AwayScore     string `json:"intAwayScore"` // Vem como string, precisaremos converter
	Status        string `json:"strStatus"`
	Date          string `json:"dateEvent"`
	Time          string `json:"strTime"`
	HomeTeamBadge string `json:"strHomeTeamBadge"`
	AwayTeamBadge string `json:"strAwayTeamBadge"`
}

// Repository implementa a interface domain.FutebolDataProvider.
type Repository struct {
	client  *http.Client
	baseURL string
	apiKey  string
}

// NewRepository é o construtor do nosso repositório.
func NewRepository(apiKey string) *Repository {
	return &Repository{
		client:  &http.Client{Timeout: 10 * time.Second},
		baseURL: "https://www.thesportsdb.com/api/v1/json/",
		apiKey:  apiKey,
	}
}

// BuscarPartidas implementa o método do contrato.
func (r *Repository) BuscarPartidas(ctx context.Context, data time.Time, slugDaLiga string) ([]domain.Partida, error) {
	// Traduz nosso slug interno para o nome que a TheSportsDB entende
	leagueName, ok := leagueSlugToName[slugDaLiga]
	if !ok {
		return nil, fmt.Errorf("liga desconhecida: %s", slugDaLiga)
	}

	dateStr := data.Format("2006-01-02")

	url := fmt.Sprintf("%s%s/eventsday.php?d=%s&l=%s",
		r.baseURL, r.apiKey, dateStr, url.QueryEscape(leagueName))

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição: %w", err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("falha ao executar requisição: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api retornou status inesperado: %s", resp.Status)
	}

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("falha ao decodificar resposta json: %w", err)
	}

	// TRADUÇÃO: Converte do modelo da API para o nosso modelo de domínio
	return paraDominio(apiResp.Events), nil
}

// paraDominio é a função "tradutora".
func paraDominio(events []event) []domain.Partida {
	partidas := make([]domain.Partida, 0, len(events))
	for _, e := range events {
		// Converte placares de string para int, com fallback para 0 em caso de erro.
		golsCasa, _ := strconv.Atoi(e.HomeScore)
		golsFora, _ := strconv.Atoi(e.AwayScore)
		id, _ := strconv.Atoi(e.ID)

		// Combina data e hora em um único time.Time
		datetimeStr := fmt.Sprintf("%sT%s", e.Date, e.Time)
		// O layout "2006-01-02T15:04:05" informa ao Go como ler a string de data/hora
		data, err := time.Parse("2006-01-02T15:04:05", datetimeStr)
		if err != nil {
			// Se a hora não puder ser parseada, usa apenas a data
			data, _ = time.Parse("2006-01-02", e.Date)
		}

		partida := domain.Partida{
			ID:       id,
			Data:     data,
			Status:   e.Status,
			TimeCasa: e.HomeTeam,
			TimeFora: e.AwayTeam,
			LogoCasa: e.HomeTeamBadge,
			LogoFora: e.AwayTeamBadge,
			GolsCasa: golsCasa,
			GolsFora: golsFora,
		}
		partidas = append(partidas, partida)
	}
	return partidas
}
