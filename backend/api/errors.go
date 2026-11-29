package api

import (
	"errors"
	"log"
	"net/http"
	"pd2/backend/data"

	"github.com/gin-gonic/gin"
)

// Klaidos, apie kurias vartotojui pasakoma konkrečiai.
// field - formos laukas, prie kurio rodyti; code naudoja game.js.
var knownErrors = []struct {
	err         error
	status      int
	msg         string
	field, code string
}{
	{err: data.ErrNotFound, status: http.StatusNotFound, msg: "Įrašas nerastas."},
	{err: data.ErrInvalidLogin, status: http.StatusUnauthorized, msg: "Neteisingas vartotojo vardas arba slaptažodis."},
	{err: data.ErrUsernameTaken, status: http.StatusConflict, msg: "Toks vartotojo vardas jau yra.", field: "username"},
	{err: data.ErrWordTaken, status: http.StatusConflict, msg: "Toks žodis jau yra.", field: "word"},
	{err: data.ErrWordInUse, status: http.StatusConflict, msg: "Žodis jau buvo žaistas arba spėtas, jo keisti ar trinti negalima."},
	{err: data.ErrNoActiveGame, status: http.StatusConflict, msg: "Nėra aktyvaus žaidimo.", code: "no_game"},
	{err: data.ErrRepeatGuess, status: http.StatusConflict, msg: "Šis žodis jau spėtas.", code: "repeat"},
	{err: data.ErrNoWordsLeft, status: http.StatusConflict, msg: "Visi žodžiai jau sužaisti."},
	{err: data.ErrInvalidGuess, status: http.StatusBadRequest, msg: "Tokio žodžio sąraše nėra."},
}

func fail(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"success": false, "message": msg})
}

// Paverčia klaidą į HTTP atsakymą. Nenumatytos klaidos priežastis rašoma tik
// į serverio žurnalą, vartotojui - bendras pranešimas.
func respondError(c *gin.Context, err error) {
	for _, k := range knownErrors {
		if errors.Is(err, k.err) {
			body := gin.H{"success": false, "message": k.msg}
			if k.code != "" {
				body["code"] = k.code
			}
			if k.field != "" {
				body["fields"] = fieldErrors{k.field: k.msg}
			}
			c.AbortWithStatusJSON(k.status, body)
			return
		}
	}
	log.Printf("%s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	fail(c, http.StatusInternalServerError, "Vidinė serverio klaida.")
}
