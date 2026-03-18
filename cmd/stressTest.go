/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/spf13/cobra"
)

// stressTestCmd represents the stressTest command
var stressTestCmd = &cobra.Command{
	Use:   "stressTest",
	Short: "Stress HTTP test",
	Long:  `Send many HTTP requests.`,
	Run: func(cmd *cobra.Command, args []string) {
		startAt := time.Now()
		fmt.Println("stressTest started")
		urlParam, _ := cmd.Flags().GetString("url")
		requests, _ := cmd.Flags().GetInt32("requests")
		concurrency, _ := cmd.Flags().GetInt32("concurrency")
		var result sync.Map

		if requests <= 0 || concurrency <= 0 {
			fmt.Println("requests and concurrency should be greater than 0")
			return
		}

		urlObj, err := url.Parse(urlParam)
		if err != nil {
			fmt.Println(err)
			return
		}
		if urlObj.Scheme != "http" && urlObj.Scheme != "https" {
			fmt.Println("URL should be http or https")
			return
		}
		if urlObj.Host == "" {
			fmt.Println("Invalid URL")
			return
		}
		fmt.Println("StressTest called with url: ", urlParam)

		var wg sync.WaitGroup
		completedRequests := int32(0)
		for i := range concurrency {
			fmt.Println("Loop ", i)
			wg.Add(1)
			go func() {
				fmt.Println("Starting thread: ", i)
				requestCount := int32(0)
				for completedRequests < requests {
					atomic.AddInt32(&completedRequests, 1)
					requestCount++
					fmt.Printf("Send request %v on thread %v\n", requestCount, i)
					resp, err := requestWithTimeout(15*time.Second, "GET", urlParam, nil)
					defer resp.Body.Close()
					if err != nil {
						fmt.Println(err)
						counter, _ := result.LoadOrStore(err.Error(), &atomic.Int32{})
						counter.(*atomic.Int32).Add(1)
						continue
					}
					counter, _ := result.LoadOrStore(resp.Status, &atomic.Int32{})
					counter.(*atomic.Int32).Add(1)
					fmt.Println("Response Status: ", resp.Status)
				}
				fmt.Println("Finish thread: ", i)
				wg.Done()
			}()
		}
		wg.Wait()
		fmt.Println("")
		fmt.Printf("Time elapsed: %v\n", time.Since(startAt))
		fmt.Printf("Completed requests: %v\n", completedRequests)
		counter200, _ := result.LoadOrStore("200 OK", &atomic.Int32{})
		fmt.Printf("Requests 200 OK: %v\n", counter200.(*atomic.Int32).Load())

		result.Range(func(key, value interface{}) bool {
			if key == "200 OK" {
				return true
			}
			fmt.Printf("Requests %v: %v\n", key, value.(*atomic.Int32).Load())
			return true
		})
	},
}

func requestWithTimeout(timeout time.Duration, method, url string, body io.Reader) (*http.Response, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)

	return resp, err
}

func init() {
	rootCmd.AddCommand(stressTestCmd)

	stressTestCmd.Flags().String("url", "", "URL for test")
	stressTestCmd.Flags().Int32("requests", 0, "Number of requests")
	stressTestCmd.Flags().Int32("concurrency", 0, "Number of concurrent requests")
	stressTestCmd.MarkFlagRequired("url")
	stressTestCmd.MarkFlagsRequiredTogether("url", "requests", "concurrency")
}
