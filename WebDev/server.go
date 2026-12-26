package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

//routing- mux
//routing -> handlers -> controllers -> handler
type DefaultHandler struct {}

func (h *DefaultHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	data := map[string]any{
		"user" : "Navneet Ranjan",
		"age" : 42,
	}
	bc, err := json.MarshalIndent(data, "", " ")
	if(err != nil ){
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return 
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(bc)	
}

func main1(){

	mux := http.NewServeMux()
	mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		htmlContent := `
			<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Sample Webpage</title>
  <style>
    body {
      font-family: system-ui, sans-serif;
      line-height: 1.6;
      max-width: 800px;
      margin: 2rem auto;
      padding: 0 1rem;
      color: #333;
    }
    header, footer {
      background: #f4f4f4;
      padding: 1rem;
      border-radius: 6px;
    }
    nav a {
      margin-right: 1rem;
      text-decoration: none;
      color: #0066cc;
    }
    section {
      margin: 2rem 0;
    }
  </style>
</head>
<body>

  <header>
    <h1>Welcome to My Webpage</h1>
    <nav>
      <a href="#about">About</a>
      <a href="#features">Features</a>
      <a href="#contact">Contact</a>
    </nav>
  </header>

  <main>
    <section id="about">
      <h2>About This Page</h2>
      <p>This is a sample <strong>HTML5</strong> document. It uses semantic tags to organize content cleanly for both users and search engines.</p>
    </section>

    <section id="features">
      <h2>Common Elements</h2>
      <ul>
        <li>Headings and paragraphs</li>
        <li>Navigation links</li>
        <li>Unordered lists</li>
        <li>Interactive forms</li>
      </ul>
    </section>

    <section id="contact">
      <h2>Sample Form</h2>
      <form action="#" method="post">
        <label for="name">Name:</label><br>
        <input type="text" id="name" name="name" placeholder="Enter your name" required><br><br>
        
        <label for="message">Message:</label><br>
        <textarea id="message" name="message" rows="4" placeholder="Write something..."></textarea><br><br>
        
        <button type="submit">Send</button>
      </form>
    </section>
  </main>

  <footer>
    <p>&copy; 2026 Sample Webpage. Built with HTML5.</p>
  </footer>

</body>
</html>
`
		log.Println(r.Body, r.RequestURI)
		w.Write([]byte(htmlContent))
	})


	mux1 := &DefaultHandler{}
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}

	if err := http.ListenAndServe(":8081", mux1); err != nil {
		log.Fatal(err)
	}

}

func (app * application) serve() error {
  srv := http.Server{
    Addr: ":8080",
    ReadTimeout: 2 * time.Second,
    Handler: app.routes(),
  }
  return srv.ListenAndServe()
}


