// package main

// import (
// 	"fmt"
// 	maths "github/orNavneet/Maths"
// 	modules "github/orNavneet/Users"
// )

// func main() {
// 	var jane modules.Users

// 	jane.Name = "Navneet"

// 	fmt.Println(jane)

// 	var navneet modules.Students
// 	navneet.Name = "Navneet Ranjan"
// 	navneet.Class = 10
// 	fmt.Println(navneet)

// 	var realNumber maths.Real
// 	realNumber.Real = 10
// 	fmt.Println(realNumber)

// 	imgNumber := maths.Imaginary{}
// 	imgNumber.Real = 10
// 	imgNumber.Img = 3
// 	fmt.Println(imgNumber)

// 	rationalNumber := maths.Rational{
// 		Numerator: 10,
// 		Denomenator: 13,
// 	}
// 	fmt.Println(rationalNumber)

// }

package main

import (
	"fmt"
	colors "github/orNavneet/Colors"
	"os"

	"github.com/olekukonko/tablewriter"
)

func main() {
	data := [][]string{
		{"Package", "Version", "Status"},
		{"tablewriter", "v0.0.5", "legacy"},
		{"tablewriter", "v1.1.5", "latest"},
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader(data[0])
	table.AppendBulk(data[1:])
	table.Render()

	redText := "This is a red text"
	blueText := "This is a blue text"
	magentaText := "This is a magenta text"
	cynaText := "This is a cyna text"
	boldRedText := "This is bold red text"

	fmt.Println(colors.Text(redText, colors.Red))
	fmt.Println(colors.Text(blueText, colors.Blue))
	fmt.Println(colors.Text(magentaText, colors.Mageta))
	fmt.Println(colors.Text(cynaText, colors.Cyan))
	fmt.Println(colors.Text(boldRedText, colors.Bold))
	
}