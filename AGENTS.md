# AGENTS.md

- Go, standard library only. No build step for the page: plain CSS and one
  JavaScript module in `web/static`, embedded.
- `internal/job` is the offer, its places and salary, and the filter.
  `internal/source` reads the sites and keeps what they had for 45 days.
  `internal/bot` has the bots, their file and the Discord posts.
  `internal/auth` is the sign-in, `internal/server` the API.

## Check

```sh
devenv shell -- bash -c 'gofumpt -l . && go vet ./... && go test -race ./...'
```

## Rules

- Only read what a site offers to programs, within its robots.txt and terms, and
  credit it. Never get around a protection. Remotive: four times a day at most.
- A webhook is a secret: it is never sent to the page, logged, or put in an error.
  Only `discord.com` is ever called with one (`bot.Hook`).
- People only get their own bots; admins also those of the team (`Bot.May`). New
  routes go through `private`, and in `TestSignInRequired`.
- What a job doesn't say never leaves it out of a filter, except remote: a job is
  only `Remote` if it says so, and "junior" alone wants jobs that say it.
- `rules` in `board.go`: raise it when what is read from an offer changes. The
  jobs stay, and everything is read again.
- `Job.Key` tells whether two are the same job; the ID also has office or remote,
  and the address for a company's own openings. `Told` has keys.
- `job/read.go` reads the pay and the tools from an offer's text, in `Finish`, before
  it is cut. A structured salary always wins. Try a change on real offers.
- Openings with one title are joined in `bot.Hits`, after the filter: joined earlier,
  a new opening gets the date and the towns of an old one, and nobody sees it.
- No consultancies (`Job.Consulting`), the user doesn't want them. The rest of what
  the companies were chosen by is in `company.go`.
- Before adding a company, look at its feed: some names belong to another company,
  or only have the tool's DEMO jobs. Only IT jobs are kept (`job.IT`).
- A job is posted once per bot: `Told` is saved with the round. Bots wait until
  every due source was read (`Settled`).
- `job/japan.go` reads how much Japanese a job needs and if it helps people to move.
  Wishes and "English or Japanese" don't count as needed. Try a change on real
  offers in both languages. `Move` is strict, `Japanese` keeps what isn't said.
- TokyoDev is read for `tokyoDevCompanies` only, those looked at first: the company's
  page, then each job's. Its feed only has the newest 20 jobs of all companies.
- Texts from the sites are plain text (`job.Text`), shown with `textContent`, and
  links must be on the site's own domain (`link`), except a company's. Discord posts tag nobody.
- `card.go` answers chat apps that preview a link, without sign-in: only the same
  few words for everyone.
- One replica: the data is a file, and two bots would post twice. During an
  update the new process waits for the old one (`bot.Lock`).
- OpenChoreo alerts on any `ERROR` log line: use Warn unless the app stops.
- The CSP allows no inline script or style.
- `workload.yaml` has no `visibility: external` on purpose, it would publish a
  second address. Its port must match `JOBS_LISTEN_PORT`.
- Pushing to `main` builds `zot.rpcu.io/public/jobs:<8-char SHA>`. Promotion to
  `public`, the production cluster, is manual. See hestia.
