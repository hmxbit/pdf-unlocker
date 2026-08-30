# PDF Unlocker

A simple web application to remove passwords from PDF files.

## Features

- Web-based interface for easy PDF unlocking.
- Uses `pdfcpu` for reliable decryption.
- Temporary storage: files are deleted shortly after processing and download.

## Getting Started

### Prerequisites

- [Docker](https://www.docker.com/get-started) installed on your machine.

### Running with Docker

1. **Build the Docker image:**
   ```bash
   docker build -t pdf-unlocker .
   ```

2. **Run the container:**
   ```bash
   docker run -p 3000:3000 pdf-unlocker
   ```

3. **Access the app:**
   Open your browser and navigate to `http://localhost:3000`.

## How to Use

1. Upload a password-protected PDF file.
2. Enter the password for the PDF.
3. Click "Unlock PDF".
4. Download the unlocked version of your file.

## Running Locally (without Docker)

If you have Go installed, you can run the server directly:

1. Clone the repository.
2. Run the server:
   ```bash
   go run server.go
   ```
3. Visit `http://localhost:3000` in your browser.

## Project Structure

- `server.go`: The HTTP server implementation.
- `main.go`: A CLI version of the unlocker.
- `index.html`: The frontend user interface.
- `Dockerfile`: Configuration for containerizing the application.
