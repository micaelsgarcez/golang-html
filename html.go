package html

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
)

// Titulo chama uma URL e retorna o título do HTML
func Titulo(urls ...string) <-chan string {
	c := make(chan string)
	for _, url := range urls {
		go func(url string) {
			resp, err := http.Get(url)
			if err != nil {
				c <- fmt.Sprintf("erro ao acessar %s: %v", url, err)
				return
			}
			defer resp.Body.Close()

			html, err := io.ReadAll(resp.Body)
			if err != nil {
				c <- fmt.Sprintf("erro ao ler %s: %v", url, err)
				return
			}

			r := regexp.MustCompile("(?i)<title>(.*?)</title>")
			matches := r.FindStringSubmatch(string(html))
			if len(matches) > 1 {
				c <- matches[1]
			} else {
				c <- fmt.Sprintf("sem título em %s", url)
			}
		}(url)
	}
	return c
}