package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

/* ---------------- INTERFACE ---------------- */

type Displayer interface {
	Display() string
}

/* ---------------- ERRORS ---------------- */

var ErrEmptyInput = errors.New("input cannot be empty")
var ErrInvalidSelection = errors.New("invalid selection")
var ErrInvalidUserCount = errors.New("invalid user count")

type InputError struct {
	Value string
	Code  int
}

func (e InputError) Error() string {
	return fmt.Sprintf("ID: %d | User typed: '%s' (Invalid)", e.Code, e.Value)
}

/* ---------------- STRUCTS ---------------- */

type Question struct {
	Text          string
	Options       []string
	CorrectAnswer int
}

func (q Question) Display() string {
	res := q.Text + "\n"
	for _, opt := range q.Options {
		res += opt + "\n"
	}
	return res
}

type UserSession struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
	Hash  string `json:"hash"`
}

/* ---------------- FUNCTIONS ---------------- */

func getUserCount() (int, error) {
	fmt.Print("How many users are playing today? ")
	var input string
	fmt.Scanln(&input)
	count, err := strconv.Atoi(input)
	if err != nil || count <= 0 {
		return 0, ErrInvalidUserCount
	}
	return count, nil
}

func getPlayerName(userIndex int) (string, error) {
	fmt.Printf("\nEnter name for Player %d: ", userIndex+1)
	reader := bufio.NewReader(os.Stdin)
	name, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ErrEmptyInput
	}
	return name, nil
}

func validateGenre(input string) (string, error) {
	switch input {
	case "1", "Sci-Fi":
		return "Sci-Fi", nil
	case "2", "Action":
		return "Action", nil
	case "3", "Comedy":
		return "Comedy", nil
	}
	inner := InputError{Value: input, Code: 400}
	return "", fmt.Errorf("%w: %w", ErrInvalidSelection, inner)
}

/* ---------------- MAIN PROGRAM ---------------- */

func main() {

	fmt.Println(" Multi-User Quiz")

	userCount, err := getUserCount()
	if err != nil {
		fmt.Println("Invalid count. Defaulting to 1 player.")
		userCount = 1
	}

	var allUsers []UserSession

	quizData := map[string][]Question{
		"Sci-Fi": {
			{"Who directed 'Inception'?", []string{"1. Spielberg", "2. Nolan", "3. Cameron", "4. Lucas"}, 2},
			{"Name of AI in '2001: A Space Odyssey'?", []string{"1. HAL 9000", "2. TARS", "3. Skynet", "4. Cortana"}, 1},
		},
		"Action": {
			{"Who played John Wick?", []string{"1. Keanu Reeves", "2. Tom Cruise", "3. Brad Pitt", "4. Pierce Brosnan"}, 1},
			{"Die Hard building?", []string{"1. Empire State", "2. Burj Khalifa", "3. Nakatomi Plaza", "4. White House"}, 3},
		},
		"Comedy": {
			{"Lead actor in Ace Ventura?", []string{"1. Adam Sandler", "2. Jim Carrey", "3. Ben Stiller", "4. Steve Carell"}, 2},
			{"Group in Hangover?", []string{"1. Frat Pack", "2. Wolfpack", "3. The Stooges", "4. Ghostbusters"}, 2},
		},
	}

	for i := 0; i < userCount; i++ {

		name, err := getPlayerName(i)
		if err != nil {
			name = fmt.Sprintf("Player %d", i+1)
		}

		/* -------- PASSWORD + HASHING -------- */

		fmt.Print("Set password: ")
		var pass string
		fmt.Scanln(&pass)

		hash, _ := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)

		fmt.Print("Re-enter password: ")
		var verify string
		fmt.Scanln(&verify)

		if bcrypt.CompareHashAndPassword(hash, []byte(verify)) != nil {
			fmt.Println("Password mismatch (continuing for demo)")
		} else {
			fmt.Println("Password verified ")
		}

		session := UserSession{Name: name, Score: 0, Hash: string(hash)}

		fmt.Printf("\n--- %s's Turn ---\n", session.Name)

		reader := bufio.NewReader(os.Stdin)

		for {
			fmt.Println("\n1. Sci-Fi | 2. Action | 3. Comedy | Type done to finish")
			fmt.Print("Choice: ")

			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(input)

			if input == "done" {
				break
			}

			selectedGenre, err := validateGenre(input)
			if err != nil {

				if errors.Is(err, ErrInvalidSelection) {
					fmt.Println("Selection Error!")
				}

				var detail InputError
				if errors.As(err, &detail) {
					fmt.Println(detail.Error())
				}
				continue
			}

			for _, q := range quizData[selectedGenre] {

				var d Displayer = q
				fmt.Print("\n" + d.Display())

				fmt.Print("Your Answer: ")
				var ansStr string
				fmt.Scanln(&ansStr)

				ans, _ := strconv.Atoi(ansStr)

				if ans == q.CorrectAnswer {
					fmt.Println("Correct!")
					session.Score += 10
				} else {
					fmt.Println("Wrong.")
				}
			}
		}

		allUsers = append(allUsers, session)
	}

	/* -------- SORT RESULTS -------- */

	sort.Slice(allUsers, func(i, j int) bool {
		return allUsers[i].Score > allUsers[j].Score
	})

	fmt.Println("\n--- FINAL RANKINGS ---")
	for i, u := range allUsers {
		fmt.Printf("%d. %s - %d pts\n", i+1, u.Name, u.Score)
	}

	/* -------- JSON SAVE -------- */

	fmt.Println("\nSaving results to JSON...")

	jsonData, err := json.MarshalIndent(allUsers, "", "  ")
	if err == nil {
		fmt.Println(string(jsonData))
	}

	/* -------- JSON LOAD -------- */

	fmt.Println("\nLoading JSON back...")

	var loaded []UserSession
	if json.Unmarshal(jsonData, &loaded) == nil {
		for _, u := range loaded {
			fmt.Println("Loaded:", u.Name, "-", u.Score)
		}
	}
}
