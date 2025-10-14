package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// CleanHTMLForLLM takes an HTML string and returns only relevant visible text
func CleanHTMLForLLM(htmlStr string) (string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return "", fmt.Errorf("error parsing HTML: %w", err)
	}

	// Remove non-content elements entirely
	doc.Find("script, style, link, head, nav, footer, iframe, noscript, form, svg, img, meta").Each(func(i int, s *goquery.Selection) {
		s.Remove()
	})

	// Remove all attributes (href, src, class, style, etc.)
	doc.Find("*").Each(func(i int, s *goquery.Selection) {
		attrs := make([]string, 0)
		for _, attr := range s.Nodes[0].Attr {
			attrs = append(attrs, attr.Key)
		}
		for _, key := range attrs {
			s.RemoveAttr(key)
		}
	})

	// Extract raw visible text
	text := strings.TrimSpace(doc.Text())

	// Collapse excessive whitespace
	spaceRegex := regexp.MustCompile(`\s+`)
	text = spaceRegex.ReplaceAllString(text, " ")

	// Remove URLs in the text itself (e.g. "https://...")
	urlRegex := regexp.MustCompile(`https?://\S+`)
	text = urlRegex.ReplaceAllString(text, "")

	// Remove leftover HTML entities
	entityRegex := regexp.MustCompile(`&#?\w+;`)
	text = entityRegex.ReplaceAllString(text, "")

	return strings.TrimSpace(text), nil
}

// func runhtmlparser() {
// 	// read results/there's_a_major_concurrency_problem_in_wine,_the_windows.html and output it to parsed_results/there's_a_major_concurrency_problem_in_wine,_the_windows.html
// 	html, err := os.ReadFile("results/there's_a_major_concurrency_problem_in_wine,_the_windows.html")
// 	if err != nil {
// 		panic(err)
// 	}
// 	cleaned, err := CleanHTMLForLLM(string(html))
// 	if err != nil {
// 		panic(err)
// 	}
// 	fmt.Println(cleaned)
// 	os.WriteFile("parsed_results/there's_a_major_concurrency_problem_in_wine,_the_windows.html", []byte(cleaned), 0644)
// }
