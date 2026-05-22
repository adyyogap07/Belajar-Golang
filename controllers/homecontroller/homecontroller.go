package homecontroller

import (
	"go-web-native/models/productmodel"
	"html/template"
	"net/http"
)

func Welcome(w http.ResponseWriter, r *http.Request) {
	products := productmodel.Getall()
	data := map[string]any{
		"products": products,
	}

	tmpl, err := template.ParseFiles("view/home/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}