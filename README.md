# Commuter

Strava automation

Commuter receives webhooks for authorised Strava users and will update activities based on a set of rules.

Examples include:
- Hiding rides and marking as commute when starting and ending at home and work
- Renaming a parkrun to its event, position and time
- Adding a lap count to the title when you've been going around in circles

## Rules

Rules are set up in the browser. Each one is a list of conditions and a list of actions, and if all the conditions match then the actions run.

Actions can set the title, set the description, mark as commute or hide the activity. Conditions, titles and descriptions can all use these values:
- `strava`: name, type, distance, durations, day, time, start and end location
- `geocode`: start and end city and country
- `parkrun`: event, position, time, age grade and PB, needs your parkrun ID
- `segments`: how many times you hit a segment
- `vars`: anything you want to name yourself, like where home is

e.g.
```
{parkrun.event_name} #{parkrun.event_number} in {parkrun.time}
```

## Usage

You'll need a Postgres database and a [Strava API application](https://www.strava.com/settings/api), with the callback domain set to wherever you're running this.

Set the following env vars:
```
STRAVA_CLIENT_ID=(Client ID from Strava application)
STRAVA_CLIENT_SECRET=(Client Secret from Strava application)
STRAVA_WEBHOOK_TOKEN=(Any random string)
SESSION_SECRET=(Any long random string)
DATABASE_DSN=(Postgres connection string)
BASE_URL=(Optional. Where it's reachable. Defaults to "http://localhost:8080")
```

Then run with Docker Compose:
```shell
$ docker compose up --build
```

Commuter doesn't register its own webhook, so you'll need to do that once by hand. It has to be running and reachable from the internet first, as Strava will call it to check the token.
```shell
$ curl https://www.strava.com/api/v3/push_subscriptions \
  -F client_id=$STRAVA_CLIENT_ID \
  -F client_secret=$STRAVA_CLIENT_SECRET \
  -F callback_url=$BASE_URL/strava/webhook \
  -F verify_token=$STRAVA_WEBHOOK_TOKEN
```

## Tests

```shell
$ COMMUTER_TEST_DSN=postgres://... go test ./...
```

Anything that needs a database is skipped if you leave out the DSN.
