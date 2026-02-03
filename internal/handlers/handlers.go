package handlers

import (
	"net/http"
)

// HomeHandler handles the home route
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(
		"Welcome to My Go Web Application! My name is Teryn Guzman. " +
			"For my semester project I will be doing the Restaurant Reservation & Table Management. " +
			"I chose the Restaurant Reservation & Table Management System because it reflects a real-world business scenario " +
			"where accurate scheduling and availability tracking are essential",
	))
}

// AboutHandler handles the about route
func AboutHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(
		"My name is Teryn Guzman. I am 20 years old. " +
			"I'm a 4th year student at the University of Belize pursuing a Bachelor’s degree in Information Technology",
	))
}

// ContactHandler handles the contact route
func ContactHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(
		"Email: 2022156098@ub.edu.bz.com | GitHub Username: Teryn-Guzman",
	))
}

// HobbyHandler handles the hobby route (creative route)
func HobbyHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(
		"My favorite hobby is playing RPG games because they allow me to explore stories, characters, and strategy.",
	))
}
