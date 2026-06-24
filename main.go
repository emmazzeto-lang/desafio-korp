package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Definindo o formato do JSON de resposta

type Resposta struct {
	Nome    string `json:"nome"`
	Horario string `json:"horario"`
}

// Criando a métrica

var (
	requisicoesTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "projeto_korp_requisicoes_total",
			Help: "Total de requisições recebidas no endpoint /projeto-korp",
		},
	)
)

// Criando a função init para registrar o contador no sistema do Go

func init() {
	prometheus.MustRegister(requisicoesTotal)
}

// Criando a função que processa as requisições na rota /projeto-korp

func handlerProjetoKorp(w http.ResponseWriter, r *http.Request) {
	// Verificando se a reposição é do tipo GET
	if r.Method != http.MethodGet {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	// Resolvendo o horário atual em formato UTC
	horarioAtual := time.Now().UTC().Format(time.RFC3339)

	// Montando a resposta com os dados exigidos
	resposta := Resposta{
		Nome:    "Projeto Korp",
		Horario: horarioAtual,
	}

	requisicoesTotal.Inc()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resposta)
}

func main() {
	// Definindo a rota e vínculo à função Header que criei
	http.HandleFunc("/projeto-korp", handlerProjetoKorp)

	// Adicionando a rota do Prometheus
	http.Handle("/metrics", promhttp.Handler())

	// Iniciando o servidor na porta 8080
	http.ListenAndServe(":8080", nil)
}
