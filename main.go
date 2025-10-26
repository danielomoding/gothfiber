package main

import (
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/gorilla/sessions"
	"github.com/joho/godotenv"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/google"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	// load .env file;
	godotenv.Load()

	r := chi.NewRouter()
	r.Use(middleware.Heartbeat("/health"))

	// gothic session;
	gothic.Store = sessions.NewCookieStore([]byte(os.Getenv("SESSION_SECRET")))

	// gothic providers;
	goth.UseProviders(google.New(
		os.Getenv("GOOGLE_KEY"), os.Getenv("GOOGLE_SECRET"), os.Getenv("GOOGLE_CALLBACK"), "openid", "email", "profile",
	))

	// home page;
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`
		<a href="/auth/google">Google Auth</a>
		`))
	})

	// begin;
	r.Get("/auth/{provider}", gothic.BeginAuthHandler)
	// google auth now;
	r.Get("/auth/{provider}/callback", func(w http.ResponseWriter, r *http.Request) {
		user, err := gothic.CompleteUserAuth(w, r)

		if err != nil {
			http.Error(w, "failed to complete", http.StatusBadGateway)
			return
		}

		cookie := http.Cookie{
			Secure:   false,
			Name:     "access_token",
			Value:    "sample token",
			Expires:  time.Now().UTC().Add(time.Minute * 15),
			MaxAge:   int(time.Minute * 15),
			Path:     "/",
			HttpOnly: false,
		}

		log.Println("user:", user)

		http.SetCookie(w, &cookie)
		respString := fmt.Sprintf("Hey %s!, you are successfully authenticated. This is your email, %s", user.Name, user.Email)
		w.Write([]byte(respString))
	})

	r.Group(func(p chi.Router) {
		// sample middleware
		p.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

				// get the access token cookie and check if the value is "some token";
				c, err := r.Cookie("access_token")

				if err != nil {
					http.Error(w, "Invalid request", http.StatusBadRequest)
					return
				}
				// check if it is not expired;
				if !c.Expires.IsZero() && time.Now().UTC().Before(c.Expires.UTC()) {
					log.Println("Now is here:", time.Now().UTC(), "expires:", c.Expires.UTC())
					http.Error(w, "Unauthorized User", http.StatusUnauthorized)
					return
				}
				log.Println("this is our sample token:", c.Value)

				next.ServeHTTP(w, r)
			})
		})

		// get something protected btw;
		p.Get("/protected", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("You are accessing something protected, btw!!!"))
		})
	})
	http.ListenAndServe(":3000", r)
}
