package git

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// directoryExists checks if a directory exists
func directoryExists(path string) bool {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}
	return err == nil && info.IsDir()
}

func Is_git_installed() error {
	out, err := exec.Command("git", "-v").Output()

	if err != nil {
		return fmt.Errorf("git not found: %s", err)
	}

	output := string(out[:])
	log.Println(output, "is installed!")
	return nil
}

func FindRepo(path string) bool {
	return directoryExists(path) && directoryExists(filepath.Join(path, ".git"))
}

func InitializeGitRepo(path string) error {
	cmd := exec.Command("git", "init", "-b", "main", path)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to initialize git repository: %s", err)
	}
	fmt.Println(string(output))
	return nil
}

func CheckoutBranch(branchName string, path string) error {
	cmd := exec.Command("git", "-C", path, "checkout", branchName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to commit changes: %v", err)
	}
	log.Println("Commit created successfully!")
	return nil
}

func CreateCommit(message string, date time.Time, path string) error {
	// cmd := exec.Command("git", "add", ".")
	// if err := cmd.Run(); err != nil {
	// 	log.Fatalf("Failed to add files to git: %v", err)
	// }
	cmd := exec.Command("git", "-C", path, "commit", "--allow-empty", "-m", message, "--date", date.Format(time.RFC3339))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to commit changes: %v", err)
	}
	log.Println("Commit created successfully!")
	return nil
}

