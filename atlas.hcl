// Configures Atlas to manage the local SQLite database from the SQL schema.
env "local" {
  src = "file://sql"
  url = "sqlite://prepdeck.db?_fk=1"
  dev = "sqlite://file?mode=memory&_fk=1"
}
