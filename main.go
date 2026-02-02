package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

var (
	requestCount uint64
	errorCount   uint64
)

func attacker(baseUrl string, wg *sync.WaitGroup, stopChan <-chan bool) {
	defer wg.Done()

	// Keep-Alive ni o'chiramiz! Har bir so'rov yangi ulanish bo'lsin (Serverga qiyinroq bo'ladi)
	tr := &http.Transport{
		DisableKeepAlives: true, 
	}
	client := &http.Client{Transport: tr, Timeout: 5 * time.Second}

	for {
		select {
		case <-stopChan:
			return
		default:
			// Har safar YANGI URL generatsiya qilamiz
			// Bu Nginx keshini aylanib o'tadi va to'g'ri PHP ga boradi
			target := fmt.Sprintf("%s?random_id=%d", baseUrl, rand.Int())

			resp, err := client.Get(target)
			if err != nil {
				atomic.AddUint64(&errorCount, 1)
			} else {
				resp.Body.Close()
				if resp.StatusCode >= 200 && resp.StatusCode < 400 {
					atomic.AddUint64(&requestCount, 1)
				} else {
					atomic.AddUint64(&errorCount, 1)
				}
			}
		}
	}
}

func main() {
	target := "https://sanakulov.uz/stress.php" 
	
	// Server "PHP Heavy" bo'lgani uchun 200 ta agent ham uni o'ldirishga yetadi
	workers := 200 
	duration := 15 * time.Second 

	var wg sync.WaitGroup
	stopChan := make(chan bool)

	fmt.Printf("🔥 Real Stress Test: %s\n", target)
	fmt.Println("Cache Busting: ON (Keshni aylanib o'tish yoqildi)")
	fmt.Printf("Agentlar: %d | Vaqt: %s\n", workers, duration)
	fmt.Println("------------------------------------------------")

	for range workers {
		wg.Add(1)
		go attacker(target, &wg, stopChan)
	}

	go func() {
		var prevCount uint64
		for {
			time.Sleep(1 * time.Second)
			currCount := atomic.LoadUint64(&requestCount)
			currErrors := atomic.LoadUint64(&errorCount)
			
			rps := currCount - prevCount
			prevCount = currCount

			// Agar RPS keskin tushib ketsa (masalan 2400 dan 50 ga), demak server o'ldi
			fmt.Printf("RPS: %d req/s | Jami: %d | Xatolar: %d\r", rps, currCount, currErrors)
		}
	}()

	time.Sleep(duration)
	close(stopChan)
	wg.Wait()

	fmt.Println("\n------------------------------------------------")
	fmt.Println("🏁 Test yakunlandi.")
}