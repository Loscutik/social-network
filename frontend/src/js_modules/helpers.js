import { postsComponent } from "./reactive_elements/postComponent";

export async function formToObj(ev) {
    const formObj = {}
    const formData = new FormData(ev.target)

    for (const [key, formEntry] of formData) { // using for loop instead of foreach for await functionality
      if (key == "password") {
        var hashedPassword = md5(formEntry);
        formObj[key] = hashedPassword; // byte array of hashed password
      } else if (key == "image") {
        if (!formEntry.name == "") {
          formObj["imageType"] = formEntry.type.split('/')[1] // for displaying img right after posting it
          const encodedImg = await encodeImageFileAsURL(formEntry); 
          formObj[key] = encodedImg;
        }
      } else {
        formObj[key] = formEntry;
      }
    }
    console.log("done converting")
    return formObj
}

export function convertDateToLocale(date) {
    const convertedDate = new Date(date)
    return convertedDate.toLocaleString("en-GB", { timeZone: "UTC" });
}

export function convertDateToDateString(date) {
  const convertedDate = new Date(date);
  return convertedDate.toDateString();
}

export function encodeImageFileAsURL(file) {
  var reader = new FileReader();
  return new Promise(resolve => {
    reader.onloadend = function () {
        resolve(reader.result)
        console.log("file converted to base64")
    };
    reader.readAsDataURL(file);
  })
}

