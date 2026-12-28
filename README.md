# RPCU Jobs

Searching bots for jobs. Each bot has its own filter and its own Discord channel:
what it finds ends up there as messages.

- **Filter** on job titles, skills, words to leave out, countries and regions,
  remote or towns for office jobs, level, contract, salary, time zone, help with a
  visa or the move, and how much Japanese is needed. The page shows what it finds
  while you type.
- **Discord**: as jobs come, or once a day. Every job is posted once, even when
  several sites have it.
- Filters to start from: platform, moving to Japan, software, security, data, systems and support.
- The first bot, for SRE, platform and DevOps engineers, is there from the start.
- Everyone with an account has their own bots. Admins share those of the team.

## Where the jobs come from

- **Companies' own career pages**: about 220 in tech, from startups to
  large ones, many of them French, chosen
  for modern technology, interesting work and good conditions. No consultancies. The list is `internal/source/company.go`.
  Their recruiting tools (Greenhouse, Lever, Ashby, Teamtailor) offer the openings
  to anyone. These jobs are open as long as they are on the company's list, in an
  office or remote.
- **General job sites**, only for bots that ask for them: Himalayas, EU Remote Jobs, We Work Remotely, Remote OK, Jobicy,
  Arbeitnow, Remotive and Working Nomads, through their API or feed.
- **Hacker News**: the month's "Who is hiring?", often startups.
- **TokyoDev**: jobs in Japan for people from abroad, only at companies whose
  employees rate them well.
- **SwissDevJobs**: IT jobs in Switzerland, with their salary.

They are named and linked to. The app reads each a few times a day. It doesn't
read pages made for people, or get around a site's protection.

The same job found in several places is one here. Only what says it is remote
counts as remote. EU Remote Jobs only gives titles and links, so its jobs have no
company, description or salary.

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
