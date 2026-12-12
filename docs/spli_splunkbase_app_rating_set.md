## spli splunkbase app rating set

Submit or update the requesting user's rating for an app

### Synopsis

Submit or update the requesting user's rating for an app.

POST /api/v2/apps/{app_id}/rating/

```
spli splunkbase app rating set <app_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read it from a file; flags override it
  -h, --help[=true|false]   help for set
      --jsonpath string     gjson path selecting what to print (default "@pretty")
      --user-rating int     The rating to submit, from 1 to 5 stars (1, 2, 3, 4, 5) (required)
```

### SEE ALSO

* [spli splunkbase app rating](spli_splunkbase_app_rating.md)	 - Splunkbase app rating API

