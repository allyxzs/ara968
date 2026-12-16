package main

// Núcleo do ARA 968 — Oceanos Inteligentes.
// Boias FICTÍCIAS simuladas e rotuladas: nenhum sensor ou satélite real
// é lido. Temperatura, pH, correntes, salinidade e ondas são gerados
// por fórmulas de brinquedo com seed fixa, com incerteza explícita.

import (
	"fmt"
	"math"
	"sort"
)

const aviso = "SIMULAÇÃO ROTULADA: boias e mar fictícios, gerados por " +
	"fórmulas de brinquedo. Não é monitoramento oceânico real; alertas e " +
	"incertezas servem para aprender o método."

type Params struct {
	Seed           int     `json:"seed"`
	Boias          int     `json:"boias"`
	AquecimentoC   float64 `json:"aquecimento_c"`
	AcidificacaoPH float64 `json:"acidificacao_ph"`
	Correnteza     float64 `json:"correnteza"`
}

func paramsDemo() Params {
	return Params{Seed: 968, Boias: 8, AquecimentoC: 0.9,
		AcidificacaoPH: 0.08, Correnteza: 1.0}
}

func (p Params) validar() error {
	if p.Boias < 3 || p.Boias > 16 {
		return fmt.Errorf("boias precisa estar entre 3 e 16")
	}
	if p.AquecimentoC < -1 || p.AquecimentoC > 4 {
		return fmt.Errorf("aquecimento_c precisa estar entre -1 e 4")
	}
	if p.AcidificacaoPH < 0 || p.AcidificacaoPH > 0.6 {
		return fmt.Errorf("acidificacao_ph precisa estar entre 0 e 0.6")
	}
	if p.Correnteza < 0.2 || p.Correnteza > 3 {
		return fmt.Errorf("correnteza precisa estar entre 0.2 e 3")
	}
	return nil
}

type Boia struct {
	Nome          string  `json:"nome"`
	Lat           float64 `json:"lat"`
	Lon           float64 `json:"lon"`
	TempC         float64 `json:"temp_c"`
	TempIncerteza float64 `json:"temp_incerteza_c"`
	AnomaliaC     float64 `json:"anomalia_c"`
	PH            float64 `json:"ph"`
	CorrenteMS    float64 `json:"corrente_ms"`
	CorrenteDir   float64 `json:"corrente_dir_graus"`
	Salinidade    float64 `json:"salinidade_psu"`
	OndasM        float64 `json:"ondas_m"`
	Alerta        string  `json:"alerta,omitempty"`
}

type Resultado struct {
	Agente            string   `json:"agente"`
	Nome              string   `json:"nome"`
	SimulacaoRotulada bool     `json:"simulacao_rotulada"`
	Aviso             string   `json:"aviso"`
	Params            Params   `json:"params"`
	DataReferencia    string   `json:"data_referencia"`
	Boias             []Boia   `json:"boias"`
	TempMediaC        float64  `json:"temp_media_c"`
	AnomaliaMediaC    float64  `json:"anomalia_media_c"`
	PHMedio           float64  `json:"ph_medio"`
	CorrenteMediaMS   float64  `json:"corrente_media_ms"`
	Alertas           []string `json:"alertas"`
}

var nomesBoias = []string{
	"Albatroz", "Baleia-Franca", "Caravela", "Dourado", "Estrela-do-Mar",
	"Farol-Perdido", "Gaivota", "Horizonte", "Ilha-Sem-Nome", "Jangada",
	"Kraken (fictício)", "Luar", "Maré-Alta", "Náutilo", "Onda-Longa", "Petrel",
}

type lcg struct{ estado uint64 }

func (l *lcg) proximo() float64 {
	l.estado = l.estado*6364136223846793005 + 1442695040888963407
	return float64(l.estado>>33) / float64(1<<31)
}

func arred(v float64, casas int) float64 {
	f := math.Pow(10, float64(casas))
	return math.Round(v*f) / f
}

func monitorar(p Params) (Resultado, error) {
	if err := p.validar(); err != nil {
		return Resultado{}, err
	}
	rng := &lcg{estado: uint64(p.Seed)*2654435761 | 1}
	r := Resultado{Agente: "ara968", Nome: "Oceanos Inteligentes",
		SimulacaoRotulada: true, Aviso: aviso, Params: p,
		DataReferencia: "2026-12-16"}
	var somaTemp, somaAnom, somaPH, somaCorr float64
	for i := 0; i < p.Boias; i++ {
		lat := -32 + float64(i%4)*9 + rng.proximo()*4  // grade fictícia
		lon := -52 + float64(i/4)*13 + rng.proximo()*5 // no Atlântico de brinquedo
		base := 27 - math.Abs(lat)*0.28                // mais frio longe do equador
		anomalia := p.AquecimentoC + (rng.proximo()-0.5)*0.9
		ph := 8.12 - p.AcidificacaoPH - rng.proximo()*0.09
		corrente := (0.25 + rng.proximo()*0.85) * p.Correnteza
		b := Boia{
			Nome: nomesBoias[i], Lat: arred(lat, 1), Lon: arred(lon, 1),
			TempC: arred(base+anomalia, 1), TempIncerteza: 0.15,
			AnomaliaC: arred(anomalia, 2), PH: arred(ph, 2),
			CorrenteMS:  arred(corrente, 2),
			CorrenteDir: arred(math.Mod(40+float64(i)*47+rng.proximo()*50, 360), 0),
			Salinidade:  arred(34.6+rng.proximo()*1.4, 1),
			OndasM:      arred(0.6+rng.proximo()*2.6*p.Correnteza, 1),
		}
		switch {
		case b.AnomaliaC > 1.5:
			b.Alerta = fmt.Sprintf("onda de calor marinha simulada (+%.2f °C)", b.AnomaliaC)
		case b.PH < 7.9:
			b.Alerta = fmt.Sprintf("pH baixo simulado (%.2f)", b.PH)
		case b.OndasM > 3.5:
			b.Alerta = fmt.Sprintf("mar grosso simulado (ondas de %.1f m)", b.OndasM)
		}
		if b.Alerta != "" {
			r.Alertas = append(r.Alertas, "boia "+b.Nome+": "+b.Alerta)
		}
		somaTemp += b.TempC
		somaAnom += b.AnomaliaC
		somaPH += b.PH
		somaCorr += b.CorrenteMS
		r.Boias = append(r.Boias, b)
	}
	n := float64(p.Boias)
	r.TempMediaC = arred(somaTemp/n, 1)
	r.AnomaliaMediaC = arred(somaAnom/n, 2)
	r.PHMedio = arred(somaPH/n, 2)
	r.CorrenteMediaMS = arred(somaCorr/n, 2)
	if len(r.Alertas) == 0 {
		r.Alertas = []string{"nenhum alerta na simulação — mar fictício calmo"}
	}
	sort.Strings(r.Alertas)
	return r, nil
}

func (r Resultado) resumoTexto() string {
	p := r.Params
	s := fmt.Sprintf("ARA 968 — Oceanos Inteligentes (carta náutica com boias amarelas)\n%s\n\n", aviso)
	s += fmt.Sprintf("params: seed=%d boias=%d aquecimento_c=%.2f acidificacao_ph=%.2f "+
		"correnteza=%.2f data_referencia=%s\n",
		p.Seed, p.Boias, p.AquecimentoC, p.AcidificacaoPH, p.Correnteza, r.DataReferencia)
	s += fmt.Sprintf("temp_media_c: %.1f\nanomalia_media_c: %.2f\nph_medio: %.2f\n"+
		"corrente_media_ms: %.2f\n", r.TempMediaC, r.AnomaliaMediaC, r.PHMedio, r.CorrenteMediaMS)
	s += fmt.Sprintf("\nalertas (%d):\n", len(r.Alertas))
	for _, a := range r.Alertas {
		s += "  - " + a + "\n"
	}
	s += "\nboias fictícias (nome lat lon temp_c±inc anomalia ph corrente ondas):\n"
	for _, b := range r.Boias {
		s += fmt.Sprintf("  %-16s %6.1f %6.1f  %5.1f±%.2f  %+5.2f  %.2f  %.2f m/s %3.0f°  %.1f m\n",
			b.Nome, b.Lat, b.Lon, b.TempC, b.TempIncerteza, b.AnomaliaC, b.PH,
			b.CorrenteMS, b.CorrenteDir, b.OndasM)
	}
	return s
}
