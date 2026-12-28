# Commuter

Strava automation

Commuter receives webhooks for authorised Strava users and will update activities based on a set of rules.

Examples include:
- Hiding rides and marking as commute when starting and ending at home and work
- Updating the title of a parkrun with the event, position and time
- Updating the title with the number of laps of a segment

## Rules

Rules are configured in the UI. Each rule has a list of conditions and a list of actions, the actions run when all of the conditions match.

Actions can set the title or description, mark as commute, or hide the activity.

The following values can be used in conditions, titles and descriptions:
- `strava`: name, type, distance, durations, day, time, start and end location
- `geocode`: start and end city and country
- `parkrun`: event, position, time, age grade and PB (requires a parkrun ID)
- `segments`: number of times a segment was completed
- `vars`: your own variables, such as home and work locations

e.g.
```
{parkrun.event_name} #{parkrun.event_number} in {parkrun.time}
```

## Usage

You'll need to ensure you have the following resources:
- Postgres database
- [Strava API application](https://www.strava.com/settings/api), with the callback domain set to the domain Commuter is running on

Set the following env vars:
```
STRAVA_CLIENT_ID=(Client ID from Strava application)
STRAVA_CLIENT_SECRET=(Client Secret from Strava application)
STRAVA_WEBHOOK_TOKEN=(Any random string)
SESSION_SECRET=(Any long random string)
DATABASE_DSN=(Postgres connection string)
BASE_URL=(Optional. Public URL. Defaults to "http://localhost:8080")
```

Then run with Docker Compose:
```shell
$ docker compose up --build
```

The Strava webhook needs to be registered once manually. Commuter should be running and publicly accessible first, as Strava will send a request to verify the token.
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

Tests requiring a database are skipped if `COMMUTER_TEST_DSN` is not set.
