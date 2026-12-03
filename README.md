# Gator

A practice project to learn Go and SQL
Command line tool for aggregating RSS feeds, saving them in a PostgreSQL database, and browsing saved posts.

## Installation

Ensure you have Go 1.26.1 (or newer) installed (https://golang.org/dl) as well as access to a Postgres database.

Then install `gator` with:
```sh
go install github.com/suzupala/gator@latest
```

## Schema

Download the repo .zip:
```sh
curl -L -o gator.zip https://github.com/suzupala/gator/archive/refs/heads/main.zip
```
Then extract the zip, enter sql/schema, and apply the migrations to the existing empty database:
```sh
unzip gator.zip
cd gator-main/sql/schema
```


Example with Goose:
```sh
go install github.com/pressly/goose/v3/cmd/goose@latest
```
In the gator-main/sql/schema directory run:
```sh
goose postgres "postgres://username:password@localhost:5432/database?sslmode=disable" up
```
Replace the url with your database connection string. 


## Config

Create a `.gatorconfig.json` file in your home dir, with the following structure:

```json
{
  "db_url": "postgres://username:password@localhost:5432/database?sslmode=disable"
}
```

Replace the values with your database connection string.

## Usage

### User commands

View all registered users:
```sh
gator users
```

Create a new user:
```sh
gator register <name>
```

Switch to an existing user:
```sh
gator login <name>
```

List the feeds the current user follows:
```sh
gator following
```

Make the current user follow an added feed:
```sh
gator follow <url>
```

Make the current user unfollow a feed:
```sh
gator unfollow <url>
```

Browse the most recent posts of the feeds the current user follows:
```sh
gator browse [limit]
```

Delete all users and follows from database:
```sh
gator reset
```

### Feed and aggregator commands

View a list of all feeds that the aggregator will scrape:
```sh
gator feeds
```

Add a feed and follow it with the current user:
```sh
gator addfeed <feed name> <url>
```

Start aggregator. Scrape feeds with a given interval:
```sh
gator agg <interval>
```
Example 30 seconds interval:
```sh
gator agg 30s
```

