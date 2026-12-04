package lessons

/*
95. Упражнение: Веб-краулер (Web Crawler)
В этом упражнении вы будете использовать средства конкурентности Go для распараллеливания веб-краулера.

Измените функцию Crawl, чтобы она загружала URL-адреса параллельно, не загружая один и тот же URL-адрес дважды.

Подсказка: вы можете хранить кэш уже загруженных URL-адресов в карте (map), но карты сами по себе не безопасны для конкурентного использования!
*/

import (
	"fmt"
	"sync"
)

type Fetcher interface {
	// Fetch returns the body of URL and
	// a slice of URLs found on that page.
	Fetch(url string) (body string, urls []string, err error)
}

// Crawl uses fetcher to recursively crawl
// pages starting with url, to a maximum of depth.

func initCrawl(urlInit string, depthInit int, fetcherInit Fetcher) {
	var visited = map[string]bool{}
	var crawl func(url string, depth int, fetcher Fetcher)

	mutex := sync.Mutex{}
	wg := sync.WaitGroup{}

	crawl = func(url string, depth int, fetcher Fetcher) {
		// TODO: Fetch URLs in parallel.
		// TODO: Don't fetch the same URL twice.
		// This implementation doesn't do either:
		defer wg.Done()
		if depth <= 0 {
			return
		}

		mutex.Lock()

		if _, ok := visited[url]; ok {
			mutex.Unlock()
			return
		}
		visited[url] = true

		mutex.Unlock()

		body, urls, err := fetcher.Fetch(url)
		fmt.Println(urls)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("found: %s %q\n", url, body)
		for _, u := range urls {
			wg.Add(1)
			go crawl(u, depth-1, fetcher)
		}
		return
	}
	wg.Add(1)
	crawl(urlInit, depthInit, fetcherInit)
	wg.Wait()
}

func RunLesson95() {
	initCrawl("https://golang.org/", 4, fetcher)
}

// fakeFetcher is Fetcher that returns canned results.
type fakeFetcher map[string]*fakeResult

type fakeResult struct {
	body string
	urls []string
}

func (f fakeFetcher) Fetch(url string) (string, []string, error) {
	if res, ok := f[url]; ok {
		return res.body, res.urls, nil
	}
	return "", nil, fmt.Errorf("not found: %s", url)
}

// fetcher is a populated fakeFetcher.
var fetcher = fakeFetcher{
	"https://golang.org/": &fakeResult{
		"The Go Programming Language",
		[]string{
			"https://golang.org/pkg/",
			"https://golang.org/cmd/",
		},
	},
	"https://golang.org/pkg/": &fakeResult{
		"Packages",
		[]string{
			"https://golang.org/",
			"https://golang.org/cmd/",
			"https://golang.org/pkg/fmt/",
			"https://golang.org/pkg/os/",
		},
	},
	"https://golang.org/pkg/fmt/": &fakeResult{
		"Package fmt",
		[]string{
			"https://golang.org/",
			"https://golang.org/pkg/",
		},
	},
	"https://golang.org/pkg/os/": &fakeResult{
		"Package os",
		[]string{
			"https://golang.org/",
			"https://golang.org/pkg/",
		},
	},
}
