// password.js - নিজের password বদলানো

$("passwordForm").addEventListener("submit", async function (event) {
  event.preventDefault();

  try {
    await api(API + "/change-password", jsonRequest("POST", {
      oldPassword: $("oldPass").value,
      newPassword: $("newPass").value
    }));

    $("passwordForm").reset();
    showMessage("dashMessage", "Password changed.");

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});
