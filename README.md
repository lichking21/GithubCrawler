# GithubCrawler

A tool to research for your personal, academic, or professional projects. 

## How it Works

1. **Search:** You enter a topic
2. **Scrape:** Background workers concurrently scrape GitHub to find repositories (extracting the repository name, owner, and description).
3. **Analyze:** The extracted data is sent to an LLM.
4. **Save:** The LLM generates a summary for each project, and the final results are saved to the database.

## Prerequisites

Everything is containerized, you only need:

* **Docker** or **Podman** installed on your machine.
* **LLM API Key** (e.g., OpenAI, Anthropic, etc.).
* **GitHub API Key** (Personal Access Token) to avoid rate limits.

## Quick Start

**1. Clone the repository**
```
git clone https://github.com/lichking21/GithubCrawler.git
cd GithubCrawler
```
**2. Configure environment variables**
Copy the template file and insert your actual API keys into the .env file:
```
cp .env.example .env
```
**3. Build and run the containers**
If you are using Podman:
```
podman-compose up -d --build 
```
If you are using Docker
```
docker-compose up -d --build
```
```
podman-compose exec rabbitmq rabbitmqctl set_policy repos-dlx '^repos_queue$' '{"dead-letter-exchange":"","dead-letter-routing-key":"repos_failed"}' --apply-to queues
```
Configure the dead-letter policy to route failed tasks to the repos_failed queue after retry attempts are exhausted.

**4. Open the application**
http://localhost:8080

<img width="1632" height="922" alt="image" src="https://github.com/user-attachments/assets/aa65068d-35e7-4cb0-8d77-f300026c8a57" />

***Note: Limit is based on your API Rate limit, use a value that is less than the maximum rate limit***
