package main

import (
	"fmt"
	"os"
	"strings"
	"text/template"
)

type EmailData struct {
	RecipientName string
	SenderName    string
	Subject       string
	Body          string
	Items         []string
	UnreadCount   int
}

func main4() {
	fmt.Println("--- Text Temaplates example ---");

	emailTemplate := `
Subject: {{ .Subject }}

{{.Body}}

{{if .Items}}
	Related Items
{{range .Items}}
	-{{.}}
{{end}}
{{end}}

{{if gt .UnreadCount 0}}
You have {{.UnreadCounts}} new message.
{{else}}
You have no new message
{{end}}

-Thanks
{{.SenderName}}
	`

	tmpl, err := template.New("email-message").Parse(emailTemplate)

	if(err != nil){
		fmt.Println(err.Error())
		os.Exit(1)
	}

	data := EmailData {
		RecipientName: "Navneet",
	SenderName    : "Kumar",
	Subject       : "Padh le bro",
	Body          : "This is the update so far",
	Items         :	[]string{"Go", "DSA", "QA"},
	UnreadCount   : 0,
	}

	var output strings.Builder

	err = tmpl.Execute(&output, data)
	if(err != nil){
		fmt.Println(err.Error())
		os.Exit(1)
	}
	fmt.Println(strings.ToUpper(output.String()))

}