export const formToObj = (ev) => {
    const postObj = {}
    const formData = new FormData(ev.target)
    formData.forEach((formEntry, key) => {
        postObj[key] = formEntry
    })
    return postObj
}