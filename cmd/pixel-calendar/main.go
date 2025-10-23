package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"rdr/pixel-calendar/internal/arrayUtils"
	"rdr/pixel-calendar/internal/git"
	"strconv"
	"strings"
	"time"
)

func main() {
    // defnie subcommands
    writeCmd := flag.NewFlagSet("write", flag.ExitOnError)
	readCmd := flag.NewFlagSet("read", flag.ExitOnError)
    
    // flags for `write`
	templateNameWrite := writeCmd.String("templateName", "calendar", "The name of the calendar txt template file to write.")

	// flags for `read`
	templateNameRead := readCmd.String("templateName", "calendar",   "The name of the calendar txt template file to read.")
	repoName := readCmd.String("repo", "canvas",                     "The name of the git repository to commit in.")
	branchName := readCmd.String("branch", "main",                   "The branch to create commits on.")
    
    // flag.Parse()

    // If no mode is specified, show usage
    if len(os.Args) < 2 {
		fmt.Println("expected 'write' or 'read' subcommands")
		printMainUsage()
        os.Exit(1)
	}

    switch os.Args[1] {
	case "write":
		writeCmd.Parse(os.Args[2:])
		generateCalendar(*templateNameWrite)
	case "read":
		readCmd.Parse(os.Args[2:])
		readCalendar(*templateNameRead, *repoName, *branchName)
    case "-h", "-help", "--help", "help":
        printMainUsage()
	default:
		fmt.Println("expected 'write' or 'read' subcommands")
        printMainUsage()
		os.Exit(1)
	}
}

func printMainUsage() {
	fmt.Println(`Usage: pixel-calendar <command> [options]

Commands:
  write   Write a calendar txt template to a file
  read    Read a calendar txt template file and generate a git repository

Run 'pixel-calendar <command> -h' for command-specific flags.`)
}

func generateCalendar(templateName string) {
    fmt.Print("Enter a year to generate a template for: ")

    reader := bufio.NewReader(os.Stdin)
    inputYearStr, _ := reader.ReadString('\n')
    inputYearStr = strings.TrimSpace(inputYearStr)

    // Parse the dates
    firstDay, err := parseYear(inputYearStr)
    if err != nil {
        fmt.Println("Error parsing first day:", err)
    }
    nextYear := firstDay.AddDate(1, 0, 0)

    var calendar []string 

    // add initial padding
    dayOfWeek := firstDay.Weekday()
    for range int(dayOfWeek) {
        // append empty string to years array
        calendar = append(calendar, "## ")
    }

    // add days of the year to calendar
    currentDay := firstDay
	for currentDay.Before(nextYear) {
		calendar = append(calendar, "00 ") // Add "00" for each day (default value)
		currentDay = currentDay.AddDate(0, 0, 1)
	}
    
    dividedArray := arrayUtils.DivideArray(calendar, 7)

    prettyString := prettyPrint(dividedArray)

    // add year in front
    prettyString = strconv.Itoa(firstDay.Year()) + "\n" +prettyString

    if saveStringToFile("./"+ templateName +".txt", prettyString) != nil {
        fmt.Println("Error saving to file:", err)
    }
    fmt.Println("File "+templateName+".txt created, now go create art!") // ugh
}

func readCalendar(templateName string, repoName string, branchName string) {
    // read the calendar file
    dat, err := os.ReadFile("./"+templateName+".txt")
    if err != nil {
        fmt.Println("Could not read calendar file:", err)
        return
    }
    
    // split the content into lines
    lines := strings.Split(string(dat), "\n")

    // get calendar year from the first line
    yearStr := lines[0]
    // remove year line from lines
    lines = lines[1:]
    
    // get the next 7 lines and discard the rest
    calendar := lines[:7]

    // split each individual line by whitespace
    dividedArray := [][]string{}
    for _, line := range calendar {
        dividedArray = append(dividedArray, strings.Fields(line))
    }

    // arrange days back into correct order for later.
    // get longest line from lines // first line should always be the longest one
    longestLineLength := len(lines[0])
    arrangedDays := []string{}
    for col := range longestLineLength {
        for row := range calendar {
            line := dividedArray[row]
            
            if col < len(line) {
                arrangedDays = append(arrangedDays, string(line[col]))
            }
            
        }
    }
    
    // Remove entries matching `##` from the arrangedDays slice
    var filteredArrangedDays []string
    for _, day := range arrangedDays {
        if !strings.HasPrefix(day, "##") {
            filteredArrangedDays = append(filteredArrangedDays, day)
        }
    }


    TrackedDate, err := parseYear(yearStr)
    if err != nil {
        fmt.Println("Error parsing year:", err)
        return
    }

    // create a new git repository if it doesn't exist
    if !git.FindRepo("./"+repoName) {
        err := git.InitializeGitRepo("./"+repoName)
        if err != nil {
            fmt.Println("Error initializing git repository:", err)
            return
        }
    }

    // switch to desired branch
    git.CheckoutBranch(branchName, "./"+repoName)

    // create empty commit for each defined value per day
    for _, day := range filteredArrangedDays {
        // convert day to int
        count, err := strconv.Atoi(day)
        if err != nil {
            fmt.Println("Error parsing count:", err)
            TrackedDate = TrackedDate.AddDate(0, 0, 1)
            continue
        }
        for range count {
            commitMsg := fmt.Sprintf("Automated: commit %d on %s", count, TrackedDate.Format("2006-01-02"))
            git.CreateCommit(commitMsg, TrackedDate, "./pixel-calendar")
        }
        // increment TrackedDate by one day
        TrackedDate = TrackedDate.AddDate(0, 0, 1)
    }

    fmt.Printf("A repository called '%s' with the branch '%s' should be ready to upload!\n", repoName, branchName)
}

func parseYear(year string) (time.Time, error) {
    // Construct date string for January 1st of the given year
    date := year + "-Jan-01"
    const layout = "2006-Jan-02"

    // Parse the constructed date string to time.Time
    parsedTime, err := time.Parse(layout, date)
    if err != nil {
        return time.Time{}, err
    }
    return parsedTime, nil
}

func prettyPrint(arr [][]string) string {
	var builder strings.Builder
	for i := range arr[0] {
		for j := 0; j < len(arr); j++ {
			if i < len(arr[j]) {
				builder.WriteString(arr[j][i])
			}
		}
		builder.WriteString("\n")
	}
	return builder.String()
}

func saveStringToFile(filename string, content string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(content)
	if err != nil {
		return err
	}
	return nil
}
