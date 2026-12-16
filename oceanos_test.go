package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestDemoDeterministicaERotulada(t *testing.T) {
	a, err := monitorar(paramsDemo())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := monitorar(paramsDemo())
	if !reflect.DeepEqual(a, b) {
		t.Fatal("demo não é determinística")
	}
	if !a.SimulacaoRotulada || !strings.Contains(a.Aviso, "SIMULAÇÃO ROTULADA") {
		t.Fatal("simulação precisa ser rotulada")
	}
	if len(a.Boias) != 8 {
		t.Fatalf("esperava 8 boias, veio %d", len(a.Boias))
	}
}

func TestFaixasSensatas(t *testing.T) {
	r, _ := monitorar(paramsDemo())
	for _, b := range r.Boias {
		if b.TempC < 10 || b.TempC > 34 || b.PH < 7.4 || b.PH > 8.3 {
			t.Fatalf("boia fora da faixa: %+v", b)
		}
		if b.TempIncerteza <= 0 {
			t.Fatal("incerteza precisa ser explícita e positiva")
		}
	}
}

func TestAquecimentoGeraAlertaDeCalor(t *testing.T) {
	p := paramsDemo()
	p.AquecimentoC = 3
	r, _ := monitorar(p)
	achou := false
	for _, a := range r.Alertas {
		if strings.Contains(a, "onda de calor marinha") {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("esperava alerta de calor, alertas: %v", r.Alertas)
	}
}

func TestAcidificacaoBaixaPH(t *testing.T) {
	limpo, _ := monitorar(paramsDemo())
	p := paramsDemo()
	p.AcidificacaoPH = 0.5
	acido, _ := monitorar(p)
	if acido.PHMedio >= limpo.PHMedio {
		t.Fatalf("pH deveria cair: %v vs %v", acido.PHMedio, limpo.PHMedio)
	}
}

func TestParametrosInvalidos(t *testing.T) {
	for _, p := range []Params{
		{Seed: 1, Boias: 2, Correnteza: 1},
		{Seed: 1, Boias: 8, AquecimentoC: 9, Correnteza: 1},
		{Seed: 1, Boias: 8, AcidificacaoPH: 2, Correnteza: 1},
		{Seed: 1, Boias: 8, Correnteza: 0},
	} {
		if _, err := monitorar(p); err == nil {
			t.Fatalf("params inválidos aceitos: %+v", p)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("gráfico não é determinístico")
	}
	if !strings.Contains(graficoSVG(), "carta do mar fictício") {
		t.Fatal("gráfico sem rótulo de simulação")
	}
}
