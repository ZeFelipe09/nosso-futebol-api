package domain

import (
	"context"
	"time"
)

// Definimos nossos próprios identificadores de liga, agnósticos de qualquer API.
const (
	BrasileiraoSerieA = "brasileirao-serie-a"
	BrasileiraoSerieB = "brasileirao-serie-b"
	CopaDoBrasil      = "copa-do-brasil"
	Libertadores      = "copa-libertadores"
)

// Partida continua igual.
type Partida struct {
	ID       int       `json:"id"`
	Data     time.Time `json:"data"`
	Status   string    `json:"status"`
	TimeCasa string    `json:"time_casa"`
	TimeFora string    `json:"time_fora"`
	LogoCasa string    `json:"logo_casa"`
	LogoFora string    `json:"logo_fora"`
	GolsCasa int       `json:"gols_casa"`
	GolsFora int       `json:"gols_fora"`
}

// FutebolDataProvider agora usa nosso slug de liga.
type FutebolDataProvider interface {
	// A assinatura do método mudou de leagueID int para slugDaLiga string
	BuscarPartidas(ctx context.Context, data time.Time, slugDaLiga string) ([]Partida, error)
}
