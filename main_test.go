package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInFahrenheit(t *testing.T) {
	casi := []struct {
		nome, indirizzo string
		stato           int
		corpo           string
	}{
		{"valore normale", "/fahrenheit?celsius=20", http.StatusOK, `{"celsius":20,"fahrenheit":68}`},
		{"valore negativo", "/fahrenheit?celsius=-40", http.StatusOK, `{"celsius":-40,"fahrenheit":-40}`},
		{"arrotonda a zero senza segno meno", "/fahrenheit?celsius=-17.7778", http.StatusOK, `{"celsius":-17.7778,"fahrenheit":0}`},
		{"arrotonda a due decimali", "/fahrenheit?celsius=36.666", http.StatusOK, `{"celsius":36.666,"fahrenheit":98}`},
		{"zero assoluto", "/fahrenheit?celsius=-273.15", http.StatusOK, `{"celsius":-273.15,"fahrenheit":-459.67}`},
		{"sotto lo zero assoluto", "/fahrenheit?celsius=-273.16", http.StatusBadRequest, `{"errore":"celsius non può essere sotto lo zero assoluto (-273.15)"}`},
		{"parametro assente", "/fahrenheit", http.StatusBadRequest, `{"errore":"celsius deve essere un numero"}`},
		{"parametro vuoto", "/fahrenheit?celsius=", http.StatusBadRequest, `{"errore":"celsius deve essere un numero"}`},
		{"testo", "/fahrenheit?celsius=caldo", http.StatusBadRequest, `{"errore":"celsius deve essere un numero"}`},
		{"NaN", "/fahrenheit?celsius=NaN", http.StatusBadRequest, `{"errore":"celsius deve essere un numero"}`},
		{"infinito", "/fahrenheit?celsius=Inf", http.StatusBadRequest, `{"errore":"celsius deve essere un numero"}`},
	}
	for _, caso := range casi {
		t.Run(caso.nome, func(t *testing.T) {
			risposta := httptest.NewRecorder()
			nuovoServer().ServeHTTP(risposta, httptest.NewRequest(http.MethodGet, caso.indirizzo, nil))
			if risposta.Code != caso.stato {
				t.Errorf("stato %d, atteso %d", risposta.Code, caso.stato)
			}
			if corpo := strings.TrimSpace(risposta.Body.String()); corpo != caso.corpo {
				t.Errorf("corpo %s, atteso %s", corpo, caso.corpo)
			}
		})
	}
}
