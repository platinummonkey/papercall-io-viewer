package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"

	"github.com/spf13/cobra"
)

var (
	submissionsFile string
	topRated        bool
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "papercall-viewer [submissions.json]",
		Short: "A conference talk submission viewer",
		Long:  "A CLI tool for reviewing conference talk submissions with rating and note-taking capabilities",
		Args:  cobra.ExactArgs(1),
		Run:   runViewer,
	}

	rootCmd.Flags().BoolVar(&topRated, "top", false, "List top rated talks in order")

	if err := rootCmd.Execute(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

func runViewer(cmd *cobra.Command, args []string) {
	submissionsFile = args[0]

	if topRated {
		listTopRated()
		return
	}

	startTUI()
}

func loadSubmissions() ([]Submission, error) {
	data, err := ioutil.ReadFile(submissionsFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read submissions file: %w", err)
	}

	var submissions []Submission
	if err := json.Unmarshal(data, &submissions); err != nil {
		return nil, fmt.Errorf("failed to parse submissions JSON: %w", err)
	}

	return submissions, nil
}

func loadUserData() (*UserData, error) {
	userDataFile := getUserDataPath()
	
	if _, err := os.Stat(userDataFile); os.IsNotExist(err) {
		return &UserData{
			FilePath: submissionsFile,
			Reviews:  make(map[string]Review),
		}, nil
	}

	data, err := ioutil.ReadFile(userDataFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read user data: %w", err)
	}

	var userData UserData
	if err := json.Unmarshal(data, &userData); err != nil {
		return nil, fmt.Errorf("failed to parse user data JSON: %w", err)
	}

	return &userData, nil
}

func saveUserData(userData *UserData) error {
	userDataFile := getUserDataPath()
	
	if err := os.MkdirAll(filepath.Dir(userDataFile), 0755); err != nil {
		return fmt.Errorf("failed to create user data directory: %w", err)
	}

	data, err := json.MarshalIndent(userData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal user data: %w", err)
	}

	if err := ioutil.WriteFile(userDataFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write user data: %w", err)
	}

	return nil
}

func getUserDataPath() string {
	baseFile := filepath.Base(submissionsFile)
	ext := filepath.Ext(baseFile)
	nameWithoutExt := baseFile[:len(baseFile)-len(ext)]
	return nameWithoutExt + "_reviews.json"
}

func listTopRated() {
	submissions, err := loadSubmissions()
	if err != nil {
		fmt.Printf("Error loading submissions: %v\n", err)
		return
	}

	userData, err := loadUserData()
	if err != nil {
		fmt.Printf("Error loading user data: %v\n", err)
		return
	}

	type ratedSubmission struct {
		submission Submission
		rating     int
	}

	var rated []ratedSubmission
	for _, sub := range submissions {
		if review, exists := userData.Reviews[sub.GetID()]; exists && review.Rating > 0 {
			rated = append(rated, ratedSubmission{
				submission: sub,
				rating:     review.Rating,
			})
		}
	}

	sort.Slice(rated, func(i, j int) bool {
		return rated[i].rating > rated[j].rating
	})

	fmt.Println("Top Rated Talks:")
	fmt.Println("================")
	for i, r := range rated {
		fmt.Printf("%d. [%d★] %s by %s\n", i+1, r.rating, r.submission.Title, r.submission.Name)
	}
}