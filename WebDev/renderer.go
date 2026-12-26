package main

import (
	"html/template"
	"net/http"
	"path"
	"path/filepath"
	"sync"
)

type TemplateRenderer struct {
	cache 			map[string]*template.Template
	mutex				sync.RWMutex
	dev					bool
	templateDir	string
}

func NewTemplateRenderer(templateDir string, isDev bool) *TemplateRenderer {
	return &TemplateRenderer{
		templateDir: templateDir,
		cache: make(map[string]*template.Template),
		dev:	isDev,
	}
}

func (t *TemplateRenderer) Render(w http.ResponseWriter, templateName string, data interface{}){
	temp, err := t.getTemplate(templateName)
	if err != nil {
		http.Error(w, error.Error(err), http.StatusInternalServerError)
		return
	}

	err = temp.ExecuteTemplate(w,"base.html", data)
	if(err != nil){
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return 
	}
}

func (t *TemplateRenderer) getTemplate(templateName string) (*template.Template, error) {
	if !t.dev {
		t.mutex.RLock()
		if temp, ok := t.cache[templateName]; ok {
			t.mutex.RUnlock()
			return temp, nil
		}
		t.mutex.RUnlock()
	}

	temp, err := t.parseTemplate(templateName)
	if err != nil{
		return nil, err
	}

	if !t.dev{
		t.mutex.Lock()
		t.cache[templateName] = temp
		t.mutex.Unlock()
	}

	return temp,nil
}

func (t *TemplateRenderer) parseTemplate(templateName string) (*template.Template, error){
	templatePath := path.Join(t.templateDir, templateName)

	files := []string{templatePath}

	layoutPath := path.Join(t.templateDir, "layout/*html")
	layouts, err := filepath.Glob(layoutPath)
	if(err == nil){
		files = append(files, layouts...)
	}

	partialPath := path.Join(t.templateDir, "partials/*html")
	partials, err := filepath.Glob(partialPath)
	if(err == nil){
		files = append(files, partials...)
	}

	temp, err := template.ParseFiles(files...)
	if(err != nil) {
		return nil, err
	}

	return temp,  nil

}