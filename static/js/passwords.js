// passwords.js - সব teacher আর student-এর login আর password
// শুধু main admin (rezon, faisal) দেখতে পারে

let passwordList = [];
let passwordRole = ""; // "" = সবাই, "Teacher", "Student", "Admin"

async function loadPasswords() {
  if (!isAdmin() || !currentUser.owner) {
    return;
  }

  try {
    passwordList = await api(API + "/passwords");
    showPasswords();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

function showPasswords() {
  const search = $("pwSearch").value.trim().toLowerCase();

  setHead("pwHead", ["ROLE", "NAME", "LOGIN (USERNAME)", "PASSWORD"]);

  const body = $("pwTable");
  body.innerHTML = "";

  let shown = 0;

  for (let i = 0; i < passwordList.length; i++) {
    const p = passwordList[i];

    // Teacher / Student / Admin button
    if (passwordRole !== "" && p.role !== passwordRole) {
      continue;
    }
    // search box
    const text = (p.name + " " + p.login + " " + p.password).toLowerCase();
    if (!text.includes(search)) {
      continue;
    }

    const tr = textRow([p.role, p.name, p.login, ""]);
    const code = document.createElement("code");
    code.textContent = p.password;
    tr.children[3].append(code);

    body.append(tr);
    shown++;
  }

  $("pwCount").textContent = "Showing " + shown + " of " + passwordList.length;

  if (shown === 0) {
    body.append(emptyRow(4, "Nothing found."));
  }
}

$("pwSearch").addEventListener("input", showPasswords);

// All / Teachers / Students / Admin button
const passwordButtons = document.querySelectorAll(".pw-filter");
for (let i = 0; i < passwordButtons.length; i++) {
  passwordButtons[i].addEventListener("click", function () {
    passwordRole = passwordButtons[i].dataset.role;

    for (let j = 0; j < passwordButtons.length; j++) {
      passwordButtons[j].classList.remove("active");
    }
    passwordButtons[i].classList.add("active");

    showPasswords();
  });
}
