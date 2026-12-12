package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func DownloadFile(url, destDir string) error {
	filename := filepath.Base(url)
	filePath := filepath.Join(destDir, filename)
	
	out, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer out.Close()

	fmt.Println("Downloading", url)
	start := time.Now()

	resp, err := http.Get(url)
	if err != nil {
		_ = os.Remove(filePath)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		out.Close()
		_ = os.Remove(filePath)
		return fmt.Errorf("Bad Status: %s", resp.Status)
	}
	
	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return err
	}

	fmt.Printf("Dowload %s took %s\n", filename, time.Since(start))
	return nil
}

func SequentialDownloader(urls []string, destDir string) error {
	if err := os.Mkdir(destDir, 0755); err != nil {
		return err
	}

	start := time.Now()
	for _, url := range urls {
		if err := DownloadFile(url, destDir); err != nil {
			fmt.Println("Error Downloading ", url, err)
			continue
		}
	} 

	fmt.Printf("Download %s took %s\n", urls, time.Since(start))
	return nil
}

type Result struct {
	URL 			string
	filename	string
	Size			int64
	Duration 	time.Duration
	Error 		error
}

func ConcurrentDownloader(urls []string, destDir string, maxConcurrent int) error {
	fmt.Println("-------------Starting Concurrent Downloader------------")

	if err := os.Mkdir(destDir, 0755); err != nil {
		return err
	}

	results := make(chan Result)
	var wg sync.WaitGroup

	limiter := make(chan struct{}, maxConcurrent)
	for _, url := range urls {
		wg.Add(1)
		go func(u string){
			defer wg.Done()
			
			limiter <- struct{}{}
			defer func() { <- limiter}()

			start := time.Now()
			fileName := filepath.Base(u)
			filePath:= filepath.Join(destDir, fileName)

			out, err := os.Create(filePath)
			if err != nil {
				results <- Result{URL: u, Error: err}
				return
			}
			defer out.Close()

			resp, err := http.Get(u)
			if(err != nil){
				results <- Result{URL: u, Error: err}
				return
			}

			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK{
				results <- Result{URL: u, Error: fmt.Errorf("Bad Status: %v", resp.StatusCode)}
				out.Close()
				os.Remove(filePath)
				return
			}
			
			size , err := io.Copy(out, resp.Body)
			if err != nil {
				results <- Result{URL: u, Error: err}
				return
			}

			results <- Result{URL: u, filename: fileName, Size: size,
				Duration: time.Since(start),
				Error: nil,
			}

		}(url)
	}

	go func(){
		wg.Wait()
		close(results)
	}()

	var totalSize int64
	var errors	[]error
	start := time.Now()
	for result := range results {
		if result.Error != nil {
			fmt.Printf("Error downloading %s: %s\n", result.URL, result.Error.Error())
			errors = append(errors, result.Error)
		}else{
			totalSize += result.Size
			fmt.Printf("Downloaded %s (%d bytes) in %s\n", result.filename, result.Size, result.Duration)
		}
	}

	startedSince := time.Since(start)
	fmt.Printf("All downloads completed in %s, Total: %d bytes\n", startedSince, totalSize)
	if len(errors) > 0 {
		return fmt.Errorf("errors downloading: %+v", errors)
	}
	return nil
}

func main8() {
	url := "https://filesamples.com/samples/document/pdf/sample3.pdf"
	err := DownloadFile(url, "./")
	if err != nil {
		fmt.Println(err)
		return
	}
	log.Print("Done")

	urls := []string {
		"https://filesamples.com/samples/document/pdf/sample1.pdf",
		"https://filesamples.com/samples/document/pdf/sample3.pdf",
		"https://filesamples.com/samples/document/csv/sample4.csv",
		"https://filesamples.com/samples/document/csv/sampl.csv", //Bad path
	}
	err = SequentialDownloader(urls, "./GoRoutine/Downloads")
	if err != nil {
		fmt.Println(err)
		return 
	}
	log.Print("Done")

	err = ConcurrentDownloader(urls, "./GoRoutine/Downloads/Concurrent", 3)
	if err != nil {
		fmt.Println(err)
		return 
	}
	log.Print("Done")
}