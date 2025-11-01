package main

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
)


func main() {

	err := generate_gallery_page()

	if err!=nil{fmt.Println(err)}
	
	components_files, err := filepath.Glob("templates/components/*.html")

	if err != nil {
		 	fmt.Print(err) 
	}

	template_object, err := template.ParseFiles(components_files...)

	if err != nil{
			fmt.Println(err)
		}

	page_data_map := Make_Page_Data_Map()

	for key, value := range page_data_map {
		
		
		err = create_page(value, key, template_object)
		
		if err != nil {
		 fmt.Print("error ", err)
		}	
	}
}

func create_page(page_data PageData, key string, template_object *template.Template ) error {
	file_path := "dist/" + key + ".html"
	out_file, err := os.Create(file_path)

	if err!=nil{return err}

	err = template_object.ExecuteTemplate(out_file, "layout", page_data)
		
	if err != nil {
		 fmt.Print(err)
	}	

	return nil
}