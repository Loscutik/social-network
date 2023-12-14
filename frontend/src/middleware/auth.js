import { ws } from "../jsModules/ws.js"

export default async function checkAuth() {
  const cookie = getCookieValue("userLoggedIn")
  if (cookie != undefined) {
    const authenticated = await checkSessionID()
    if (authenticated) {
      ws.launchWebsocket()
      console.log(ws.connection)
      // launch websocket here
      return true
    }
  } 
  return false // TODO: change to false once db is working
}

function getCookieValue(name) {
  const regex = new RegExp(`(^| )${name}=([^;]+)`)
  const match = document.cookie.match(regex)
  if (match) {
    return match[2]
  }
}

async function checkSessionID() {
  const init = {
    method: "GET",
    credentials: 'include' // this will send the cookie in the request
  }
  try {
    const resp = await fetch("http://localhost:8000/checkAuth", init)
    if (resp.ok) {
      return true
    } else {
      throw new Error(resp.statusText);
    }
  } catch (err) {
    console.log(err)
    return false
  }
}