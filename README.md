# pixel-calendar

<img src="./img/Banner.png" width="100%">

A silly little program to draw on a git commit calender

> [!NOTE]
> Pre compiled binary blobs are available on the release page!

## How To Use

> [!TIP]
> Use run `pixel-calendar` command to see all arguments and a short explanation.

### 1. Create a Template Callendar

Before we can start drawing on your git commit calendar, we first need a canvas to work on.

1. Use the `pixel-calendar -write` command to generate a template calendar txt file.
2. Next, it will ask you to enter a year (`Enter a year to generate a template for:`). 
This is the calendar year you want to draw on. Enter `2077` for example and press enter.
   - if there was no error message, then you did it!
3. A new txt file should be appear in the directory. Usually called `calendar.txt`, find it and open it.

### 2. Drawing in the template txt

Its very simple in theory, but a little hard to visualize it in your head.

Once you have generated and opened the calendar txt template, you should see something similar to this:
```
2024
## 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 
00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 
00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 
00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 
00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 
00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 
00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 00 
```
Each set of `00` you see represents a square on your git commit calendar.
To draw on it, you simply replace the numbers (`00`) with the amount of commits you want to be on that square (ex. `04` -> 4 commits).
Depending on how many commits you have on each square, its color value will shift to a different green.

### 3. Generating the Commits

Once you have finished drawing, you can generate the commits in a repository.

1. Run the commands `pixel-calendar read` to generate a git repository with the commits in.

That should be it, now you can upload the repo to your git server and check your calender!
The default name of the git repo is `canvas`.

## Building the Project

### Requirements

- Git
- Go v1.25

### Building the executable

1. Clone the repository and navigate to it in a terminal.
2. Pull all dependancies using `go get` command
3. Build the project using `go build ./cmd/pixel-calendar` command.
   - The binary should be in the same directory.
