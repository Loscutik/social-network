# about

This is the server for the database and api requests etc. This does not host the front end of the application.




# session/cookie

when user logs in, have it create a uuid v4 as a session ID, then store it in the database, then send the cookie in the response, so that the frontend server can use it.