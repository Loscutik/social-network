import { formToObj } from "./helpers"
import { currentUser } from "./reactive_elements/userComponent"
import ws from "./ws"

export async function sendLogin(event) {
    const loginObj = formToObj(event)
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

export async function sendRegister(registerObj, event) {
    const init = {
      method: "POST",
      body: JSON.stringify(registerObj),
      headers: {},
    };
    try {
        const resp = await fetch("http://localhost:8000/registerUser", init)
        if (resp.ok) {
            sendLogin(event) // if registering user went fine, then we log the user in
        } else {
            
            const parsedResp = await resp.json()
            throw new Error(parsedResp);
            console.log(parsedResp)
            return parsedResp.Errors
            
        }
    } catch (err) {
        console.log(err)
        alert(err)
    }
}
