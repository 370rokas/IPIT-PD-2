package api

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const maxBodyBytes = 64 << 10

// Lietuviškos raidės, skaitmenys ir _ . - (tas pats kaip users trigeriuose schema.sql)
var usernameRe = regexp.MustCompile(`^[A-Za-z0-9ĄČĘĖĮŠŲŪŽąčęėįšųūž_.-]{3,32}$`)

// Lygiai 5 lietuviškos raidės (tas pats kaip words CHECK faile schema.sql)
var wordRe = regexp.MustCompile(`^[a-ząčęėįšųūž]{5}$`)

// Lauko pavadinimas -> klaidos pranešimas
type fieldErrors map[string]string

func (f fieldErrors) username(s string) {
	if !usernameRe.MatchString(s) {
		f["username"] = "3-32 simboliai: raidės, skaičiai, _ . -"
	}
}

// bcrypt riboja baitus, o ne simbolius
func (f fieldErrors) password(s string) {
	switch {
	case utf8.RuneCountInString(s) < 8:
		f["password"] = "Bent 8 simboliai."
	case len(s) > 72:
		f["password"] = "Per ilgas: daugiausiai 72 baitai (lietuviškos raidės užima po 2)."
	}
}

func (f fieldErrors) role(s string) {
	if s != "player" && s != "admin" {
		f["role"] = "Netinkama rolė."
	}
}

// Jei yra klaidų, išsiunčia jas ir grąžina false
func (f fieldErrors) ok(c *gin.Context) bool {
	if len(f) > 0 {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"success": false, "message": "Pataisyk pažymėtus laukus.", "fields": f,
		})
	}
	return len(f) == 0
}

func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
}

// Nepavykus pats išsiunčia klaidos atsakymą
func bindJSON(c *gin.Context, req any) bool {
	err := c.ShouldBindJSON(req)
	var tooBig *http.MaxBytesError
	switch {
	case errors.As(err, &tooBig):
		fail(c, http.StatusRequestEntityTooLarge, "Užklausa per didelė.")
	case err != nil:
		fail(c, http.StatusBadRequest, "Netinkama užklausa.")
	}
	return err == nil
}

// Nepavykus pats išsiunčia klaidos atsakymą
func bindFilter(c *gin.Context, filter any) bool {
	// Sugadintą užklausos dalį Go tyliai praleistų ir filtras nebūtų pritaikytas
	_, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err == nil {
		err = c.ShouldBindQuery(filter)
	}
	if err != nil {
		fail(c, http.StatusBadRequest, "Netinkamas filtras.")
		return false
	}
	if d, ok := filter.(interface{ Valid() bool }); ok && !d.Valid() {
		return fieldErrors{"to": "Pabaiga negali būti ankstesnė už pradžią."}.ok(c)
	}
	return true
}
