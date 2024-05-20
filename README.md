# Ascii-Art-Web

## Description
Ascii-Art-Web is a web server application that allows users to convert text into ASCII art using various banners. The project extends the functionality of the original ascii-art project by providing a web-based graphical user interface (GUI) for easier interaction.

## Authors
- [Your Name]

## Usage

### How to Run
1. **Install Go**: Ensure you have [Go](https://golang.org/dl/) installed on your machine.
2. **Clone the Repository**:
   ```bash
   git clone https://github.com/yourusername/ascii-art-web.git
   cd ascii-art-web

### Run the Server:
    go run main.go

### Open Web Browser: Navigate to http://localhost:8080 to use the application.
Implementation Details
Algorithm
The core algorithm converts text into ASCII art based on the selected banner. It supports the following banners:

* shadow
* standard
* thinkertoy
### HTTP Endpoints
GET /: Sends the main HTML page.
### Status Codes:
* 200 OK: Page served successfully.
* 404 Not Found: Template or resource not found.
* 500 Internal Server Error: Unhandled server error.
POST /ascii-art: Receives text and banner type, then returns the generated ASCII art.
Status Codes:
* 200 OK: ASCII art generated successfully.
* 400 Bad Request: Incorrect request format.
* 404 Not Found: Template or banner not found.
* 500 Internal Server Error: Unhandled server error.
### Instructions
HTTP Server
The HTTP server is implemented in Go.
HTML templates are located in the templates directory at the project root.
The code adheres to Go's best practices.
Main Page Requirements
Text Input: For entering the text to be converted to ASCII art.
Banner Selection: Radio buttons or a select dropdown to choose the banner type.
Submit Button: Sends a POST request to /ascii-art and displays the result on the page.
Displaying Results
The result from the POST request can be displayed either:
On a new page (/ascii-art route).
On the same home page by appending the result.
Allowed Packages
Only standard Go packages are allowed.

## Authors:
belmaayo: boubkerelmaayouf@gmail.com
mfadil: fadil@gmail.com
yaouzzdo: yassine@gmail.com