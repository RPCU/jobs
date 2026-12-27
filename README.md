# RPCU Jobs

Searching bots for jobs. Each bot has its own filter and its own Discord channel:
what it finds ends up there as messages.

- **Filter** on job titles, skills, words to leave out, countries and regions,
  remote, level, contract, salary and time zone. The page shows what it finds
  while you type.
- **Discord**: as jobs come, or once a day. Every job is posted once, even when
  several sites have it.
- The first bot, for SRE, platform and DevOps engineers, is there from the start.
- Everyone with an account has their own bots. Admins share those of the team.

## Where the jobs come from

Himalayas, EU Remote Jobs, We Work Remotely, Remote OK, Jobicy, Arbeitnow and
Remotive, through what they offer to programs (an API or a feed). They are named
and linked to, as they ask. The app reads each a few times a day. It doesn't read
pages made for people, or get around a site's protection.

EU Remote Jobs only gives titles and links, so its jobs have no company, skills
or salary here.

## Settings

| Variable                                     | Default           |                                                  |
| -------------------------------------------- | ----------------- | ------------------------------------------------ |
| `JOBS_PUBLIC_URL`                            |                   | Address people open, `https://…`                 |
| `JOBS_OIDC_ISSUER`                           |                   | OpenID Connect provider                          |
| `JOBS_OIDC_CLIENT_ID`, `_OIDC_CLIENT_SECRET` |                   | Redirect address: `<public URL>/auth/callback`   |
| `JOBS_ADMIN_GROUP`                           |                   | Group (claim `groups`) that has the team's bots  |
| `JOBS_TIMEZONE`                              | `Europe/Paris`    | Of the bots that post once a day, at 9:00        |
| `JOBS_DATA_FILE`                             | `/data/jobs.json` | The bots. `found.json`, next to it, has the jobs |
| `JOBS_LISTEN_PORT`                           | `8080`            |                                                  |
| `JOBS_DEMO`                                  | `false`           | Made-up jobs, no sign-in, nothing read or sent   |

## Development

```sh
devenv shell -- go run .   # http://127.0.0.1:8080, demo
devenv shell -- go test ./...
```
