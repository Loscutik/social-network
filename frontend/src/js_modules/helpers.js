export const formToObj = (ev) => {
    const postObj = {}
    const formData = new FormData(ev.target)
    formData.forEach((formEntry, key) => {
        if (key == "password") {
          var hashedPassword = md5(formEntry);
          postObj[key] = hashedPassword; // byte array of hashed password     encoder.encode(hashedPassword)
        } else {
          postObj[key] = formEntry;
        }
    })
    return postObj
}

export function convertDateToLocale(date) {
    const convertedDate = new Date(date)
    return convertedDate.toLocaleString("en-GB", { timeZone: "UTC" });
}

export function convertDateToDateString(date) {
  const convertedDate = new Date(date);
  return convertedDate.toDateString();
}

export async function encodeImageFileAsURL(file) {
  var reader = new FileReader();
  return new Promise(resolve => {
    reader.onloadend = function () {
        resolve(reader.result)
    };
    reader.readAsDataURL(file);
  })
  
}