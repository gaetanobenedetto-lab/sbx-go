# sbx-go

API di prova in Go che converte le temperature. Il codice viene modificato da agenti AI che lavorano in una sandbox:
le regole che seguono sono in `AGENTS.md` e quelle del prodotto in `docs/prodotto.md`.

```bash
curl 'http://localhost:8081/fahrenheit?celsius=20'
# {"celsius":20,"fahrenheit":68}
```

Ogni modifica passa da una pull request, con test superati e l'approvazione di una persona.
