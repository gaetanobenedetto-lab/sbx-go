// Un'API di prova che converte le temperature.
package main

import (
	"encoding/json"
	"log"
	"math"
	"net/http"
	"strconv"
	"time"
)

const zeroAssoluto = -273.15 // in gradi Celsius

type conversione struct {
	Celsius    float64 `json:"celsius"`
	Fahrenheit float64 `json:"fahrenheit"`
}

type errore struct {
	Errore string `json:"errore"`
}

func main() {
	server := &http.Server{Addr: ":8081", Handler: nuovoServer(), ReadHeaderTimeout: 5 * time.Second}
	log.Println("In ascolto su http://localhost:8081")
	log.Fatal(server.ListenAndServe())
}

func nuovoServer() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /fahrenheit", inFahrenheit)
	return mux
}

// inFahrenheit risponde a GET /fahrenheit?celsius=20.
func inFahrenheit(w http.ResponseWriter, r *http.Request) {
	celsius, err := strconv.ParseFloat(r.URL.Query().Get("celsius"), 64)
	// ParseFloat accetta anche "NaN" e "Inf", che non sono temperature.
	if err != nil || math.IsNaN(celsius) || math.IsInf(celsius, 0) {
		rispondi(w, http.StatusBadRequest, errore{"celsius deve essere un numero"})
		return
	}
	if celsius < zeroAssoluto {
		rispondi(w, http.StatusBadRequest, errore{"celsius non può essere sotto lo zero assoluto (-273.15)"})
		return
	}
	rispondi(w, http.StatusOK, conversione{Celsius: celsius, Fahrenheit: arrotonda(celsius*9/5 + 32)})
}

// arrotonda tiene due decimali.
func arrotonda(valore float64) float64 {
	arrotondato := math.Round(valore*100) / 100
	// math.Round restituisce -0 per i valori piccoli e negativi (per esempio -0.004):
	// senza questo controllo la risposta JSON conterrebbe "fahrenheit":-0.
	if arrotondato == 0 {
		return 0
	}
	return arrotondato
}

func rispondi(w http.ResponseWriter, stato int, corpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(stato)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		log.Println("risposta non inviata:", err)
	}
}
