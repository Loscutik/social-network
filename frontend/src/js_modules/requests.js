import {wsResponseRouter} from "./ws_router"

// here we make the fetch requests to the server
export async function fetchUserPosts() {
    const init = {
        method: "POST",
    }
    try {
        const resp = await fetch("http://localhost:8000/getUserPosts", init)
        if (resp.ok) {
            const parsedResp = await resp.json()
            return parsedResp
        } else {
            throw new Error(resp.statusText)
        }
    } catch (err) {
        console.log(err)
    }
}

export async function sendLogin(event) {
    const loginObj = {}
    new FormData(event.target).forEach((formEntry, key) => {
        if (key=="password") {
            var hashedPassword = md5(formEntry)
            loginObj[key] = hashedPassword
        } else {
            loginObj[key] = formEntry
        }
    })
    const init = {
        method: "POST",
        body: JSON.stringify(loginObj) 
    }
    try {
        const resp = await fetch("http://localhost:8000/loginUser", init)
        if (resp.ok) {
            const parsedResp = await resp.json()
            console.log(parsedResp)
            
            document.cookie = "userLoggedIn" + "=" + (parsedResp.SessionID || "")  +"; expires="+ Date.now()+3600 + ";SameSite=None; Secure; path=/";
            window.location.href = "/";
            // add the sessionID from response into cookies, then redirect the url to /home
            return
        } else {
            throw new Error(resp.statusText)
        }
    } catch (err) {
        console.log(err)
        return "Invalid credentials"
    }
}

export async function sendRegister(event) {
    const loginObj = {}
    const formData = new FormData(event.target)
    formData.forEach((formEntry, key) => {
        if (key=="password") {
            var hashedPassword = md5(formEntry)
            let encoder = new TextEncoder();
            loginObj[key] = hashedPassword; // byte array of hashed password     encoder.encode(hashedPassword)
        } else {
            loginObj[key] = formEntry
        }
        
        
    })
    console.log(loginObj)
    const init = {
        method: "POST",
        body: JSON.stringify(loginObj), 
        headers: {
        }
    }
    try {
        const resp = await fetch("http://localhost:8000/registerUser", init)
        if (resp.ok) {
            sendLogin(event) // if registering user went fine, then we log the user in
        } else {
            throw new Error(parsedResp)
            const parsedResp = await resp.json()
            console.log(parsedResp)
            return parsedResp.Errors
            
        }
    } catch (err) {
        console.log(err)
        alert(err)
    }
}

export async function sendLogout() {
    const init = {
        method: "POST",
        credentials: 'include', // this will send the cookie in the request
    }
    try {
        const resp = await fetch("http://localhost:8000/logout", init)
        if (resp.ok) {
            console.log("logout ok")
            // TODO: import ws variable and close websocket connection
            document.cookie = "userLoggedIn=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/;"; 
            window.location.href = "/";
        } else {
            
            const parsedResp = await resp.json()
            throw new Error(parsedResp)
        }
    } catch (err) {
        console.log(err)
        alert(err)
    }
}


export async function submitPost(e) {
    const postObj = {}
    const formData = new FormData(e.target)
    formData.forEach((formEntry, key) => {
        postObj[key] = formEntry
    })
    console.log(postObj)
    const init = {
        method: "POST",
        body: JSON.stringify(postObj) ,
        credentials: 'include', // this will send the cookie in the request
    }
    try {
        const resp = await fetch("http://localhost:8000/submitPost", init)
        if (resp.ok) {
            const parsed = await resp.json()
            console.log(parsed)
        } else {
            
            const parsedResp = await resp.json()
            console.log(parsedResp)
            return parsedResp.Errors
            throw new Error(parsedResp)
        }
    } catch (err) {
        console.log(err)
        alert(err)
    }
}


/*
export async function getAllPosts() {
    try {
        const init = {
            method: "GET",
            credentials: 'include', // this will send the cookie in the request
        }
        const resp = await fetch("https://jsonplaceholder.typicode.com/posts", init) // placeholder endpoint //http://localhost:8000/getAllPosts
        if (resp.ok) {
            const parsed = await resp.json()
            //console.log(parsed)
            return parsed
        } else {
            throw new Error(resp.statusText)
        }
    } catch (error) {
        
        console.log(error)
        return error
    }
}*/