package main

import (
	"fetch"
	"fmt"
	"os"
	"strings"
	"golang.org/x/net/html"
)

func main() {
		x :=    fetch.Get("https://nz-portfolio.netlify.app/")
		fmt.Println(x)
		doc, err := html.Parse(strings.NewReader(x))
		fmt.Println(doc)
   
		if err != nil {
				fmt.Fprintf(os.Stderr, "get outline error %v\n", err)
				os.Exit(1)
		}
		getHtmlTags(nil, doc)
		testTags(nil, doc)
}

func testTags (stack []string , n *html.Node) {
     stack = append(stack, n.Data)
     fmt.Println("\n----------------------------")
     fmt.Println(n.FirstChild)
}


func getHtmlTags(stack []string, n *html.Node) {

		if n.Type == html.ElementNode {
				stack = append(stack, n.Data)
				fmt.Println(stack)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
				getHtmlTags(stack, c)
		}
}
