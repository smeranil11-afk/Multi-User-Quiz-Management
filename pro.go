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

/* INTERFACE*/

type Displayer interface {
	Display() string
}

/*ERRORS*/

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

/*  STRUCTS */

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
}

/* AUTH STRUCTS */

type UserAccount struct {
	Username string `json:"username"`
	Password string `json:"password"` // This will store the hash
}

var UserDBPath = "users.json"

/* POINTER METHODS */

// AddPoints uses a pointer receiver (Call by Reference)
func (u *UserSession) AddPoints(points int) {
	u.Score += points
}

// UpdateNameValue demonstrates Call by Value
func UpdateNameValue(u UserSession, newName string) {
	u.Name = newName // Only changes local copy
}

// UpdateNamePointer demonstrates Call by Reference
func UpdateNamePointer(u *UserSession, newName string) {
	u.Name = newName // Changes original
}

/*FUNCTIONS */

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

func validateGenre(input string, options []string) (string, error) {
	index, err := strconv.Atoi(input)
	if err != nil || index < 1 || index > len(options) {
		inner := InputError{Value: input, Code: 400}
		return "", fmt.Errorf("%w: %w", ErrInvalidSelection, inner)
	}
	return options[index-1], nil
}

/* AUTH LOGIC */

func loadUsers() ([]UserAccount, error) {
	data, err := os.ReadFile(UserDBPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []UserAccount{}, nil
		}
		return nil, err
	}
	var users []UserAccount
	err = json.Unmarshal(data, &users)
	return users, err
}

func saveUsers(users []UserAccount) error {
	data, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(UserDBPath, data, 0644)
}

func registerUser(reader *bufio.Reader) error {
	users, err := loadUsers()
	if err != nil {
		return err
	}

	fmt.Print("Enter new username: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	for _, u := range users {
		if u.Username == username {
			return errors.New("username already exists")
		}
	}

	// Password cannot be empty
	fmt.Print("Enter password: ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)
	if password == "" {
		return errors.New("password cannot be empty")
	}

	// Re-enter password confirmation
	fmt.Print("Re-enter password: ")
	confirmPassword, _ := reader.ReadString('\n')
	confirmPassword = strings.TrimSpace(confirmPassword)
	if password != confirmPassword {
		return errors.New("passwords do not match")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	users = append(users, UserAccount{Username: username, Password: string(hash)})
	return saveUsers(users)
}

func loginUser(reader *bufio.Reader) (*UserSession, error) {
	users, err := loadUsers()
	if err != nil {
		return nil, err
	}

	fmt.Print("Username: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Print("Password: ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	for _, u := range users {
		if u.Username == username {
			err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
			if err == nil {
				return &UserSession{Name: username, Score: 0}, nil
			}
			return nil, errors.New("invalid password")
		}
	}
	return nil, errors.New("user not found")
}

/* CONCURRENCY */

func syncScores(u UserSession, resultsChan chan<- string) {
	// Simulate background processing
	resultsChan <- fmt.Sprintf("✅ Background sync complete for %s", u.Name)
}

/*MAIN PROGRAM */

func main() {
	fmt.Println("=== Multi-User Quiz System ===")

	reader := bufio.NewReader(os.Stdin)
	var activeSessions []UserSession

	// Before login: show Register and Login only
	for {
		fmt.Println("\n1. Register | 2. Login | 3. Exit")
		fmt.Print("Choice: ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			if err := registerUser(reader); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Registration successful!")
			}
		case "2":
			// First user logs in
			session, err := loginUser(reader)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Printf("Logged in as %s!\n", session.Name)
			activeSessions = append(activeSessions, *session)

			// Ask how many total users are playing
			count, err := getUserCount()
			if err != nil {
				fmt.Println("Error:", err)
				activeSessions = []UserSession{} // reset
				continue
			}

			// Register or Login remaining users
			for i := 1; i < count; i++ {
				fmt.Printf("\nPlayer %d:\n", i+1)
				for {
					fmt.Println("1. Register | 2. Login")
					fmt.Print("Choice: ")
					pc, _ := reader.ReadString('\n')
					pc = strings.TrimSpace(pc)

					if pc == "1" {
						// Register first, then login
						if err := registerUser(reader); err != nil {
							fmt.Println("Error:", err)
							continue
						}
						fmt.Println("Registration successful! Now login.")
						s, err := loginUser(reader)
						if err != nil {
							fmt.Println("Error:", err)
							continue
						}
						fmt.Printf("Logged in as %s!\n", s.Name)
						activeSessions = append(activeSessions, *s)
						break
					} else if pc == "2" {
						// Direct login
						s, err := loginUser(reader)
						if err != nil {
							fmt.Println("Error:", err)
							continue
						}
						fmt.Printf("Logged in as %s!\n", s.Name)
						activeSessions = append(activeSessions, *s)
						break
					} else {
						fmt.Println("Invalid choice.")
					}
				}
			}

			// After all users logged in, show only Start Quiz and Exit
			for {
				fmt.Println("\n1. Start Quiz | 2. Exit")
				fmt.Print("Choice: ")
				c, _ := reader.ReadString('\n')
				c = strings.TrimSpace(c)

				switch c {
				case "1":
					runQuiz(activeSessions)
				case "2":
					fmt.Println("Goodbye!")
					return
				default:
					fmt.Println("Invalid choice.")
				}
			}

		case "3":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func runQuiz(allUsers []UserSession) {
	// 2-level structure: Field -> Topic -> Questions
	quizData := map[string]map[string][]Question{
		"Movies": {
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
		},
		"Music": {
			"Pop": {
				{"Who is the King of Pop?", []string{"1. Elvis Presley", "2. Michael Jackson", "3. Prince", "4. Freddie Mercury"}, 2},
				{"Which singer is known as 'Queen of Pop'?", []string{"1. Beyonce", "2. Rihanna", "3. Madonna", "4. Lady Gaga"}, 3},
			},
			"Rock": {
				{"Which band performed 'Bohemian Rhapsody'?", []string{"1. The Beatles", "2. Led Zeppelin", "3. Queen", "4. Pink Floyd"}, 3},
				{"Who is the lead vocalist of AC/DC?", []string{"1. Mick Jagger", "2. Brian Johnson", "3. Robert Plant", "4. Axl Rose"}, 2},
			},
			"Classical": {
				{"Who composed the 'Moonlight Sonata'?", []string{"1. Mozart", "2. Bach", "3. Beethoven", "4. Chopin"}, 3},
				{"Which composer was deaf when he wrote his 9th Symphony?", []string{"1. Bach", "2. Mozart", "3. Handel", "4. Beethoven"}, 4},
			},
		},
		"Sports": {
			"Football": {
				{"Who has won the most FIFA World Cup titles?", []string{"1. Germany", "2. Argentina", "3. Brazil", "4. France"}, 3},
				{"Which club has won the most UEFA Champions League titles?", []string{"1. Barcelona", "2. Bayern Munich", "3. Real Madrid", "4. Liverpool"}, 3},
			},
			"Athletics": {
				{"Which sport is Usain Bolt associated with?", []string{"1. Swimming", "2. Cycling", "3. Sprinting", "4. Gymnastics"}, 3},
				{"In which event did Neeraj Chopra win Olympic gold?", []string{"1. Shot Put", "2. Discus Throw", "3. Hammer Throw", "4. Javelin Throw"}, 4},
			},
			"Cricket": {
				{"Who holds the record for most Test runs?", []string{"1. Ricky Ponting", "2. Sachin Tendulkar", "3. Brian Lara", "4. Jacques Kallis"}, 2},
				{"Which country hosted the first Cricket World Cup?", []string{"1. Australia", "2. India", "3. England", "4. West Indies"}, 3},
			},
		},
		"Geography": {
			"Capitals": {
				{"What is the capital of Australia?", []string{"1. Sydney", "2. Melbourne", "3. Canberra", "4. Brisbane"}, 3},
				{"What is the capital of Canada?", []string{"1. Toronto", "2. Vancouver", "3. Montreal", "4. Ottawa"}, 4},
			},
			"Rivers & Mountains": {
				{"Which is the longest river in the world?", []string{"1. Amazon", "2. Nile", "3. Yangtze", "4. Mississippi"}, 2},
				{"Which is the highest mountain in the world?", []string{"1. K2", "2. Kangchenjunga", "3. Mount Everest", "4. Lhotse"}, 3},
			},
			"Countries": {
				{"Which is the largest country by area?", []string{"1. China", "2. USA", "3. Canada", "4. Russia"}, 4},
				{"Which country has the most natural lakes?", []string{"1. Russia", "2. Canada", "3. USA", "4. Brazil"}, 2},
			},
		},
		"IT & Computers": {
			"Programming": {
				{"Who invented the Linux kernel?", []string{"1. Bill Gates", "2. Steve Jobs", "3. Linus Torvalds", "4. Dennis Ritchie"}, 3},
				{"Which language is primarily used for Android development?", []string{"1. Swift", "2. Python", "3. Java", "4. C++"}, 3},
			},
			"Hardware": {
				{"What does RAM stand for?", []string{"1. Random Access Memory", "2. Read Access Module", "3. Run Access Mode", "4. Random Array Memory"}, 1},
				{"What does CPU stand for?", []string{"1. Central Processing Unit", "2. Core Processing Unit", "3. Central Program Utility", "4. Computer Processing Unit"}, 1},
			},
			"Internet": {
				{"What does HTTP stand for?", []string{"1. HyperText Transfer Protocol", "2. High Transfer Text Protocol", "3. HyperText Transmission Port", "4. Hybrid Transfer Text Protocol"}, 1},
				{"Who founded Microsoft?", []string{"1. Steve Jobs", "2. Elon Musk", "3. Bill Gates", "4. Mark Zuckerberg"}, 3},
			},
		},
	}

	// List of fields in order
	fields := []string{"Movies", "Music", "Sports", "Geography", "IT & Computers"}

	reader := bufio.NewReader(os.Stdin)

	for i := range allUsers {
		session := &allUsers[i]
		fmt.Printf("\n--- %s's Turn ---\n", session.Name)

		completedTopics := make(map[string]bool) // tracks "Field:Topic" completed
		totalTopics := 0
		for _, topics := range quizData {
			totalTopics += len(topics)
		}

		for {
			// Build list of available fields (only show fields not fully completed)
			availableFields := []string{}
			for _, f := range fields {
				allDone := true
				for t := range quizData[f] {
					if !completedTopics[f+":"+t] {
						allDone = false
						break
					}
				}
				if !allDone {
					availableFields = append(availableFields, f)
				}
			}

			// Show only available fields
			fmt.Println("\n=== SELECT A FIELD ===")
			for fi, f := range availableFields {
				fmt.Printf("%d. %s\n", fi+1, f)
			}
			fmt.Printf("%d. Exit\n", len(availableFields)+1)
			fmt.Print("Choice: ")

			fieldInput, _ := reader.ReadString('\n')
			fieldInput = strings.TrimSpace(fieldInput)

			// Exit option - break out and calculate score with current points
			exitChoice := strconv.Itoa(len(availableFields) + 1)
			if fieldInput == exitChoice {
				fmt.Printf("\nExiting quiz. Current score for %s: %d pts\n", session.Name, session.Score)
				break
			}

			fieldIndex, err := strconv.Atoi(fieldInput)
			if err != nil || fieldIndex < 1 || fieldIndex > len(availableFields) {
				fmt.Println("Invalid field selection!")
				continue
			}
			selectedField := availableFields[fieldIndex-1]

			// Show only incomplete topics under the selected field
			topics := quizData[selectedField]
			topicList := []string{}
			for t := range topics {
				topicList = append(topicList, t)
			}
			sort.Strings(topicList)

			// Filter to only remaining (not completed) topics
			remainingTopics := []string{}
			for _, t := range topicList {
				if !completedTopics[selectedField+":"+t] {
					remainingTopics = append(remainingTopics, t)
				}
			}

			fmt.Printf("\n=== %s TOPICS ===\n", selectedField)
			for ti, t := range remainingTopics {
				fmt.Printf("%d. %s\n", ti+1, t)
			}
			fmt.Printf("%d. Back\n", len(remainingTopics)+1)
			fmt.Print("Choice: ")

			topicInput, _ := reader.ReadString('\n')
			topicInput = strings.TrimSpace(topicInput)

			// Back to field selection
			backChoice := strconv.Itoa(len(remainingTopics) + 1)
			if topicInput == backChoice {
				continue
			}

			topicIndex, err := strconv.Atoi(topicInput)
			if err != nil || topicIndex < 1 || topicIndex > len(remainingTopics) {
				fmt.Println("Invalid topic selection!")
				continue
			}
			selectedTopic := remainingTopics[topicIndex-1]
			topicKey := selectedField + ":" + selectedTopic

			// Run questions for selected topic
			fmt.Printf("\n--- %s: %s ---\n", selectedField, selectedTopic)
			for _, q := range topics[selectedTopic] {
				var d Displayer = q
				fmt.Print("\n" + d.Display())
				fmt.Print("Your Answer: ")
				var ansStr string
				fmt.Scanln(&ansStr)
				ans, _ := strconv.Atoi(ansStr)

				if ans == q.CorrectAnswer {
					fmt.Println("Correct!")
					session.AddPoints(10)
				} else {
					fmt.Println("Wrong.")
				}
			}

			completedTopics[topicKey] = true

			// After all topics completed, automatically show score and move to next user
			if len(completedTopics) == totalTopics {
				fmt.Println("\nAll topics completed!")
				fmt.Printf("Score for %s: %d pts\n", session.Name, session.Score)
				break
			}
		}
	}

	/* SORT & FINAL RESULTS */
	sort.Slice(allUsers, func(i, j int) bool {
		return allUsers[i].Score > allUsers[j].Score
	})

	fmt.Println("\n--- FINAL RANKINGS ---")
	for i, u := range allUsers {
		fmt.Printf("%d. %s - %d pts\n", i+1, u.Name, u.Score)
	}

	// Announce the winner (first player after sorting has highest score)
	fmt.Printf("\n🏆 Winner: %s with %d pts! Congratulations!\n", allUsers[0].Name, allUsers[0].Score)

	/* CONCURRENCY DEMO */
	fmt.Println("\n--- Background Score Sync ---")
	resultsChan := make(chan string, len(allUsers))
	for _, u := range allUsers {
		go syncScores(u, resultsChan)
	}
	for i := 0; i < len(allUsers); i++ {
		fmt.Println(<-resultsChan)
	}

	/* JSON SAVE DEMO */
	fmt.Println("\nSaving session results to JSON...")
	jsonData, _ := json.MarshalIndent(allUsers, "", "  ")
	fmt.Println(string(jsonData))
}
