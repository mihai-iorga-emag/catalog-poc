# Postman

1. In Postman choose Import and select `collection.json` and `environment.json`.
2. Select the environment "catalog-poc local" and set `baseUrl` to the running service.
3. Send a request. Optional query parameters are included but switched off.

Each request checks the documented status and the required fields. From the command line: `npx newman run collection.json -e environment.json`.

The specification declares no authentication, so the collection contains none.
