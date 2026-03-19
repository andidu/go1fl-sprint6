package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// Returns contents of index.html file to the client
func HandleRoot(res http.ResponseWriter, req *http.Request) {
	dir, err := os.Getwd()
	if err != nil {
		log.Println("Unable to get working directory", err)
		res.WriteHeader(http.StatusInternalServerError)
		return
	}

	data, err := os.ReadFile(dir + "/../index.html")
	// Workaround for tests
	dataTests, errTests := os.ReadFile(dir + "/index.html")

	if err != nil && errTests != nil {
		log.Println("Error reading index.html file", err)
		res.WriteHeader(http.StatusInternalServerError)
		return
	}

	if err == nil {
		res.Write(data)
	} else {
		res.Write(dataTests)
	}
}

// Parses form, process file data and returns processed data to the client
func HandleUpload(res http.ResponseWriter, req *http.Request) {
	file, _, err := req.FormFile("myFile")
	if err != nil {
		log.Println("Unable to get file", err)
		res.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		log.Println("Unable to read file", err)
		res.WriteHeader(http.StatusInternalServerError)
		return
	}

	var recodedString = service.ConvertMorse(string(data))
	var filename = "output" + time.Now().UTC().String()

	err = os.WriteFile(filename, []byte(recodedString), 0644)
	if err != nil {
		log.Println("Unable to write to local file", err)
		res.WriteHeader(http.StatusInternalServerError)
		return
	}

	res.Write([]byte(recodedString))
}
