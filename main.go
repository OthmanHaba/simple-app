package main

import (
	"bufio"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
)

type PageData struct {
	AppName string
}

func main() {
	err := loadEnv(".env")
	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	http.HandleFunc("/", indexHandler)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	appName := os.Getenv("APP_NAME")
	if appName == "" {
		appName = "Default Go App"
	}

	tmpl := template.Must(template.New("index").Parse(`
<!DOCTYPE html>
<html>
<head>
	<title>{{.AppName}}</title>
</head>
<body>
	<h1>{{.AppName}}</h1>

	<p>Simple counter served from Go</p>

	<h2 id="count">0</h2>
	<button onclick="increment()">Increase</button>

	<script>
		let count = 0;

		function increment() {
			count++;
			document.getElementById("count").innerText = count;
		}
	</script>
</body>
</html>
`))

	w.Header().Set("Content-Type", "text/html")
	tmpl.Execute(w, PageData{
		AppName: appName,
	})
}

func loadEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		value = strings.Trim(value, `"'`)

		os.Setenv(key, value)
	}

	return scanner.Err()
}
