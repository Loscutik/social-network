import ws from "./ws"
import {wsResponseRouter} from "./ws_router"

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
            
            // TODO: import ws variable and close websocket connection
            ws.closeWebsocket()
            document.cookie = "userLoggedIn=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/;"; 
            window.location.href = "/";
            console.log("ws after logout ", ws.connection)
            console.log("logout ok");
        } else {
            
            const parsedResp = await resp.json()
            throw new Error(parsedResp)
        }
    } catch (err) {
        console.log(err)
        alert(err)
    }
}

