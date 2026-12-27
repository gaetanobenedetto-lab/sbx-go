# Come deve funzionare il prodotto

`sbx-go` è un'API che converte temperature. Queste regole valgono per ogni endpoint, anche quando il task non le ripete.

## Regole

1. **Risposta:** JSON con la temperatura ricevuta e quella convertita, per esempio `{"celsius":20,"fahrenheit":68}`.
2. **Precisione:** il valore convertito ha al massimo due decimali.
3. **Valore obbligatorio:** se la temperatura manca, è vuota o non è un numero, l'endpoint risponde 400.
4. **Zero assoluto:** una temperatura sotto -273,15 °C riceve un errore 400. Lo zero assoluto è valido.
5. **Errori:** JSON con il solo campo `errore`, in italiano.

## Stato attuale

C'è un solo endpoint: `GET /fahrenheit?celsius=20`.
