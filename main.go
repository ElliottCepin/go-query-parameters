package main

import (
	"net/http"
	"fmt"
	"log"
	"strconv"
)

func serveConvert(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()
	converted := false

	if (values.Get("fahrenheit") != "") {
		converted = true
		f, ok := strconv.Atoi(values.Get("fahrenheit"))
		if (ok != nil) {
			fmt.Fprint(w, "Value could not be converted to celsius")
		} else {
			converted = true
			fmt.Fprintf(w, "%q F = %v C", f, (float64(f) - 32.0) * (5.0/9.0))
		}
	}

	if (values.Get("celsius") != "") {
		converted = true
		c, ok := strconv.Atoi(values.Get("celcius"))
		if (ok != nil) {
			fmt.Fprint(w, "Value could not be converted to fahrenheit")
			fmt.Fprint(w, ok)
		} else {
			converted = true
			fmt.Fprintf(w, "%q F = %v C", c, (float64(c) * (9.0/5.0)) + 32)
		}
	}

	if (!converted) {
		fmt.Fprintf(w, "Oops, you didn't request fahrenheit or celsius...")
	}
}

func main() {
	http.HandleFunc("/convert", serveConvert)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
