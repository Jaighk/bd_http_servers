package main

import (
	"log"
	"net/http"
)

func main() {
	const port string = "8080"
	const filepathRoot string = "."

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(filepathRoot)))
	/* NOTE:
	 * "/" 			: URL path
	 * filePathRoot : the local filesystem path
	 *
	 * When a request arrives at http://localhost:8080/, the http.FileServer takes the URL path and looks inside filepathRoot on your computer's filesystem for a matching file (or index.html if requesting a directory root).
	 * So:
	 *  - "/" defines what URL triggers the file server.
	 *  - filepathRoot defines where on disk the files are actually stored.
	 */

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(server.ListenAndServe())
}
