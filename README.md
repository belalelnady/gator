What have I learned in this project
- using sqlc, goose and how go conenct to postgres
- using context.Context
- handling xml
- function wrapping & adapter
- closures
- Types : 
    - sql.NullString
    - sql.NullTime

# Gator

Gator is a command-line RSS feed aggregator written in Go. It allows users to follow RSS feeds, collect posts in a PostgreSQL database, and browse the latest posts directly from the terminal.

## What I learned

I built Gator as a personal learning project to improve my understanding of Go, relational databases, and backend development.

Throughout this project, I learned:

##### Database integration

- Connecting a Go application to PostgreSQL using `database/sql`.
- Using `sqlc` to generate type-safe Go code from SQL queries.
- Using Goose to manage database schema migrations.
- Writing SQL queries with joins, foreign keys, and unique constraints.
- Handling duplicate records and database errors.

##### Go concepts

- Using `context.Context` when working with database operations and HTTP requests.
- Function wrapping and the adapter pattern.
- Using closures to implement middleware.
- Passing dependencies to functions.
- Error handling and error wrapping using `fmt.Errorf` and `%w`.
- Working with tickers and channels to schedule recurring operations.

##### HTTP and data parsing

- Fetching data from external RSS feeds using HTTP requests.
- Parsing XML into Go structs using `encoding/xml`.
- Parsing publication dates using `time.Parse`.
- Converting command-line arguments into integers using `strconv`.

##### Nullable database types

- Understanding the difference between Go zero values and SQL `NULL`.
- Using `sql.NullString` to represent nullable text values.
- Using `sql.NullTime` to represent nullable timestamps.
- Checking the `Valid` field before accessing nullable values.

##### CLI development

- Building a command-line application with multiple commands.
- Handling command-line arguments and input validation.
- Implementing middleware for commands that require a logged-in user.
- Reading and updating a JSON configuration file.

The primary goal of this project was to gain practical experience with Go by building a complete application that interacts with external services, processes data, and stores it in a relational database.

## Prerequisites

Before installing Gator, make sure you have the following installed:

- [Go](https://go.dev/doc/install)
- [PostgreSQL](https://www.postgresql.org/download/) version 15 or later
- [Goose](https://github.com/pressly/goose) for database migrations

## Installation

Install the Gator CLI using:

```bash
go install github.com/belalelnady/gator@latest
```

## Database setup

Start PostgreSQL or use Docker:

```bash
sudo service postgresql start
```

Connect to PostgreSQL:

```bash
sudo -u postgres psql
```

Create a database named `gator`:

```sql
CREATE DATABASE gator;
```

Set a password for the PostgreSQL user if you haven't already:

```sql
ALTER USER postgres PASSWORD 'your_password';
```


## Configuration

Create a configuration file named `.gatorconfig.json` in your home directory:

```bash
touch ~/.gatorconfig.json
```

Add the following JSON configuration:

```json
{
    "db_url": "postgres://postgres:your_password@localhost:5432/gator?sslmode=disable",
    "current_user_name": ""
}
```

Replace `your_password` with your PostgreSQL password.

Gator automatically updates `current_user_name` when you register or log in as a user.

## Database migrations

Clone the repository to access the database migration files:

```bash
git clone https://github.com/belalelnady/gator.git
cd gator
```

Install Goose:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Run the database migrations:

```bash
goose -dir sql/schema postgres "postgres://postgres:your_password@localhost:5432/gator?sslmode=disable" up
```

The migrations create the following tables:

- `users`: Stores registered users.
- `feeds`: Stores RSS feeds.
- `feed_follows`: Stores relationships between users and the feeds they follow.
- `posts`: Stores posts collected from RSS feeds.

## Available commands

### Register a user

Create a new user and log in:

```bash
gator register alice
```

### Log in

Switch to an existing user:

```bash
gator login alice
```

### List users

Display all registered users:

```bash
gator users
```

### Add a feed

Add a new RSS feed to the database:

```bash
gator addfeed "Go Blog" https://go.dev/blog/feed.atom
```

### List feeds

Display all available feeds:

```bash
gator feeds
```

### Follow a feed

Follow an existing feed using its URL:

```bash
gator follow https://go.dev/blog/feed.atom
```

### List followed feeds

Display the feeds followed by the current user:

```bash
gator following
```

### Unfollow a feed

Stop following a feed:

```bash
gator unfollow https://go.dev/blog/feed.atom
```

### Aggregate posts

Start collecting posts from RSS feeds at a specified interval:

```bash
gator agg 30s
```

The aggregator selects the next feed to fetch, retrieves its posts, and saves them to the database. Duplicate posts are ignored.

The aggregator runs continuously until stopped with `Ctrl+C`.

Supported duration examples:

```bash
gator agg 10s
gator agg 1m
gator agg 5m
```

### Browse posts

Display the latest posts from feeds followed by the current user:

```bash
gator browse
```

By default, the command displays up to two posts.

You can provide an optional limit:

```bash
gator browse 10
```

## Getting started

Register a user and add an RSS feed:

```bash
gator register alice
gator addfeed "Boot.dev Blog" https://blog.boot.dev/index.xml
```

Start the aggregator in one terminal:

```bash
gator agg 30s
```

Open another terminal and browse the collected posts:

```bash
gator browse 5
```