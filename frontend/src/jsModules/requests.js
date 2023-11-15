// here we make the fetch requests to the server

export async function fetchUserPosts() {
    const init = {
        method: "POST",
        'Access-Control-Allow-Origin': "http://localhost:8000"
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
        loginObj[key] = formEntry
    })
    const init = {
        method: "POST",
        'Access-Control-Allow-Origin': "http://localhost:8000",
        body: loginObj
    }
    try {
        const resp = await fetch("http://localhost:8000/loginUser", init)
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

export async function sendRegister(event) {
    const loginObj = {}
    new FormData(event.target).forEach((formEntry, key) => {
        loginObj[key] = formEntry
    })
    const init = {
        method: "POST",
        'Access-Control-Allow-Origin': "http://localhost:8000",
        body: loginObj
    }
    try {
        const resp = await fetch("http://localhost:8000/registerUser", init)
        if (resp.ok) {
            sendLogin(event) // if registering user went fine, then we log the user in
        } else {
            throw new Error(resp.statusText)
        }
    } catch (err) {
        console.log(err)
    }
}
