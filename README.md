### Postgres startup
1. Start postgresql with `brew services start postgresql`
2. Enter postgres with `psql postgres`
3. Exit with `\q`
4. Stop postgresql with `brew services stop postgresql`

### Using migrations with goose
**From root of project**
1. Create a new table with: `goose -dir db/migrations create <name of file> sql`
    -> example: `goose -dir db/migrations create create_circles sql`
    * makes something like: `db/migrations/20260501035453_create_circles.sql` where the string of numbers is the timestamp.
2. You'll get an empty migrations file.
3. Fill it with your table details.
4. The db package will automatically apply any new migrations.

#### Notes
    * Old migrations do not run again
    * Goose tracks what’s already applied
    * Schema changes = new migration file, not edits  
**Do this**
    * Always create a new migration for changes
    * Keep migrations small and focused
    * Trust Goose to skip already-applied ones
**Do NOT do this**
    * Don’t edit old migrations after they’ve run
    * Don’t manually change schema outside migrations
