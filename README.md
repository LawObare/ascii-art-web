## ASCII Art Web

## Description
ASCII Art Web is a web application written in Go that converts user-provided text into ASCII art banners. The application provides a graphical user interface where users can enter text, choose a banner style (standard, shadow, or thinkertoy), and generate the corresponding ASCII art output directly in the browser.

The server is built using Go's standard net/http package and handles HTTP requests, template rendering, static file serving, and custom error pages.

## Authors
Michael Clay Ochieng
Joy Lamka
Lawrence Obare

## Usage: How to Run
Clone the repository:
git clone <repository-url>
cd ascii-art-web

## Run the application:
go run .
Open your browser and navigate to:
http://localhost:8080
Enter text in the input field.

## Select a banner style:
standard
shadow
thinkertoy
Click Convert to ASCII to generate the ASCII art.

## Implementation Details: Algorithm
The application processes user input using the following algorithm:

Receive text and banner style from an HTTP POST request.

## Validate the request data:

Ensure the text field is present.
Ensure a valid banner style is selected.
Load the selected banner template from the assets directory.

Normalize newline characters (\r\n and \n) to ensure consistent processing across operating systems.

Split the input text into individual lines.

## For each character in a line:

Determine its ASCII value.
Locate the corresponding 8-line representation in the selected banner file.

## Construct the ASCII art row by row:

Iterate through the 8 rows of each character.
Append matching rows horizontally to form complete output lines.
Combine all generated lines into a single ASCII art result.

Render the result inside the web interface and return an appropriate HTTP response.

## Handle errors using custom status pages:

400 Bad Request
404 Not Found
500 Internal Server Error
