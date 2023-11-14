// here we make the fetch requests to the server

export async function fetchUserPosts() {
    const init = {
        method: "POST",
        'Access-Control-Allow-Origin': "*"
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
    const loginForm = Array.from(new FormData(event.target))
    console.log(loginForm)
}

export async function sendRegister(event) {
    const loginForm = Array.from(new FormData(event.target))
    console.log(loginForm)
}

