# Commuter

Strava automation. Finish an activity and Commuter edits it for you, based on rules you set up in the browser.

I built it to hide my rides to and from work and mark them as commutes. It also does things like:

- Rename a parkrun with the event, position and time
- Put a lap count in the title when you're going around in circles
- Rename anything that starts or ends in a certain city

## Rules

A rule is a list of conditions and a list of actions. When they all match, the actions run.

Conditions can use:

- `strava`: name, type, distance, durations, day, time, and start and end location
- `geocode`: start and end city and country
- `parkrun`: event, position, time, age grade and PB, once you've added your parkrun ID
- `segments`: how many times you covered a Strava segment in the activity
- `vars`: your own named values, like where home is

Actions can set the title or description, mark an activity as a commute, or hide it. Titles and descriptions can use any of the values above:

```
{parkrun.event_name} #{parkrun.event_number} in {parkrun.time}
```

## Running it

You'll need a Postgres database and a [Strava API application](https://www.strava.com/settings/api) with its callback domain set to wherever you're running this.

| Variable | |
|---|---|
| `STRAVA_CLIENT_ID` | from your Strava application |
| `STRAVA_CLIENT_SECRET` | from your Strava application |
| `DATABASE_DSN` | Postgres connection string |
| `SESSION_SECRET` | any long random string |
| `STRAVA_WEBHOOK_TOKEN` | any random string, used once below |
| `BASE_URL` | where it's reachable, defaults to `http://localhost:8080` |

Export those, then:

```
docker compose up --build
```

Tables get created in their own `commuter` schema on startup.

Strava needs to be told where to send new activities. Commuter doesn't do this itself, so run it once, with Commuter up and reachable from the internet:

```
curl https://www.strava.com/api/v3/push_subscriptions \
  -F client_id=$STRAVA_CLIENT_ID \
  -F client_secret=$STRAVA_CLIENT_SECRET \
  -F callback_url=$BASE_URL/strava/webhook \
  -F verify_token=$STRAVA_WEBHOOK_TOKEN
```

## Tests

```
COMMUTER_TEST_DSN=postgres://... go test ./...
```

Without a database, the tests that need one are skipped.
