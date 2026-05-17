package routes

import (
	"net/http"
	"net/mail"
	"regexp"

	goaway "github.com/TwiN/go-away"
	"github.com/gin-gonic/gin"
)

func bindJSON(c *gin.Context, req interface{}) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid request")
		return false
	}
	return true
}

func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

func respondMessage(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"message": message})
}

var usernameRegex = regexp.MustCompile("^[a-zA-Z0-9_]{3,20}$")
var (
	lowercaseRegex = regexp.MustCompile("[a-z]")
	uppercaseRegex = regexp.MustCompile("[A-Z]")
	digitRegex     = regexp.MustCompile(`\d`)
)

func validateUsername(c *gin.Context, username string) bool {
	if !usernameRegex.MatchString(username) {
		respondError(c, http.StatusBadRequest, "Invalid username format")
		return false
	}
	if goaway.IsProfane(username) {
		respondError(c, http.StatusBadRequest, "Inappropriate username")
		return false
	}
	return true
}

func validateEmail(c *gin.Context, email string) bool {
	if _, err := mail.ParseAddress(email); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid email format")
		return false
	}
	return true
}

func validatePassword(c *gin.Context, password string) bool {
	if len(password) < 8 || !lowercaseRegex.MatchString(password) || !uppercaseRegex.MatchString(password) || !digitRegex.MatchString(password) {
		respondError(c, http.StatusBadRequest, "Password must be at least 8 characters and include uppercase, lowercase, and number")
		return false
	}
	return true
}
