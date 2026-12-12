## spli splunkbase app rating set

Rate an app from 1 to 5 stars

### Synopsis

Give an app your rating, or change the one you gave. The app's rating count and
average are printed.

POST /api/v2/apps/{app_id}/rating/

```
spli splunkbase app rating set <app_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read them from a file; flags override them
  -h, --help[=true|false]   Show help for set
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
      --user-rating int     The rating to submit, from 1 to 5 stars (1, 2, 3, 4, 5) (required)
```

### SEE ALSO

* [spli splunkbase app rating](spli_splunkbase_app_rating.md)	 - Show and set your rating of an app

