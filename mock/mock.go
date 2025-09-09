package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

var mu sync.Mutex

type SubmitRequest struct {
	UserID string `json:"user_id"`
	Answer string `json:"answer"`
}

type SubmitResponse struct {
	Correct bool `json:"correct"`
	Winner  bool `json:"winner"`
}

// Simulate N users submitting answers concurrently
func MockUsers(n int) {
	var wg sync.WaitGroup
	wg.Add(n)
	var correctCount, incorrectCount int
	var winnerID string
	for i := 1; i <= n; i++ {
		go func(id int) {
			defer wg.Done()

			// random delay to simulate network jitter
			delay := time.Duration(rand.Intn(991)+10) * time.Millisecond
			// fmt.Println("Delay", delay)
			time.Sleep(delay)

			// randomly assign correct/incorrect
			answer := "no"
			if rand.Intn(2) == 0 {
				answer = "yes"
			}

			req := SubmitRequest{
				UserID: fmt.Sprintf("user-%d", id),
				Answer: answer,
			}

			body, _ := json.Marshal(req)
			resp, err := http.Post("http://localhost:8080/submit", "application/json", bytes.NewReader(body))
			if err != nil {
				fmt.Printf("user-%d failed: %v\n", id, err)
				return
			}
			defer resp.Body.Close()

			var r SubmitResponse
			if err := json.NewDecoder(resp.Body).Decode(&r); err == nil {
				fmt.Printf("user-%d => correct=%v winner=%v\n", id, r.Correct, r.Winner)
				mu.Lock()
				if r.Correct {
					correctCount++
					if r.Winner {
						winnerID = req.UserID
					}
				} else {
					incorrectCount++
				}
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()
	fmt.Println("✅ All mock users finished")
	fmt.Printf("Correct answers:   %d\n", correctCount)
	fmt.Printf("Incorrect answers: %d\n", incorrectCount)
	if winnerID != "" {
		fmt.Printf("🏆 Winner: %s\n", winnerID)
	} else {
		fmt.Println("⚠️  No winner (no correct answers)")
	}
}
