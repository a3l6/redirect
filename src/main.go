package main

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
)

func handler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	redirect := query.Get("url")

	if redirect == "" {
		return
	}

	u, err := url.Parse(redirect)
	if err != nil {
		return
	}

	fmt.Println(u.Scheme + "://" + u.Hostname() + u.Path)

	http.Redirect(w, r, u.Scheme+"://"+u.Hostname()+u.Path, http.StatusFound)
}

func main() {
	fmt.Println("Running on port " + os.Getenv("PORT"))
	http.HandleFunc("/", handler)
	http.ListenAndServe(":"+os.Getenv("PORT"), nil)
}
