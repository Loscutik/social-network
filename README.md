# social-network

This is a project made with Javascript with Vue as a framework running on the Vite server in the frontend and Go that handles all the requests/responses and SQLite that handles database operations in the backend.

# installation

install node dependencies
you need to have nodeJS installed in your WSL2 along with npm.

# usage

In WSL/Linux:
After cloning the repo, go into main directory in terminal and launch command: `sh run_project.sh`. This will launch the frontend of the website.
Then open *A NEW* terminal in `backend` directory and run command `go run .`. This will run the backend server of the project.

To stop the app, press `Ctrl+C` while focused in terminal

In Windows:
Go to the `/frontend` repository and run:
`npm install`
`npm run dev`
Then go to the `/backend` repository and run:
`go run .`

#TODO: have it run on docker eventually


# 
You will have to create a Facebook-like social network that will contain the following features:

Followers
Profile
Posts
Groups
Notification
Chats