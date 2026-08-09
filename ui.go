// ui.go
package main

import (
	"net/http"
)

func chatHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, World!"))
}
