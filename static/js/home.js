

let loginRole = "student"; 


const LOGIN_TEXT = {
  student: {
    label: "Your name",
    button: "Login as Student →",
    hint: "Username = your name, Password = your Registration No."
  },
  teacher: {
    label: "Your name",
    button: "Login as Teacher →",
    hint: "Username = your name, Password = your Teacher ID (e.g. t011)."
  },
  admin: {
    label: "Admin username",
    button: "Login as Admin →",
    hint: "Only the school administrator can log in here."
  }
};


function setLoginRole(role) {
  if (!LOGIN_TEXT[role]) {
    role = "student";
  }
  loginRole = role;

  const tabs = document.querySelectorAll(".lp-tab");
  for (let i = 0; i < tabs.length; i++) {
    if (tabs[i].dataset.role === role) {
      tabs[i].classList.add("active");
    } else {
      tabs[i].classList.remove("active");
    }
  }

  $("usernameLabel").textContent = LOGIN_TEXT[role].label;
  $("loginButton").textContent = LOGIN_TEXT[role].button;
  $("loginHint").textContent = LOGIN_TEXT[role].hint;
}


function unlockField(input) {
  input.removeAttribute("readonly");
}


function clearLoginFields() {
  $("username").value = "";
  $("password").value = "";
  $("username").setAttribute("readonly", "");
  $("password").setAttribute("readonly", "");
}

 

function goLogin(role) {
  if (role) {
    setLoginRole(role);
  }
  clearLoginFields();

  document.body.classList.add("show-login");
  if (location.hash !== "#login") {
    history.pushState(null, "", "#login");
  }
  window.scrollTo(0, 0);

  setTimeout(function () {
    $("username").focus();
  }, 50);
}


function leaveLogin() {
  document.body.classList.remove("show-login");
}


function togglePassword() {
  const input = $("password");
  const button = $("passToggle");

  if (input.type === "password") {
    input.type = "text";
    button.classList.add("showing"); 
    button.title = "Hide password";
  } else {
    input.type = "password";
    button.classList.remove("showing");
    button.title = "Show password";
  }
}


function hidePassword() {
  $("password").type = "password";
  $("passToggle").classList.remove("showing");
  $("passToggle").title = "Show password";
}


function toggleHomeMenu() {
  $("hpNav").classList.toggle("open");
}


function addNoticeLine(box, text) {
  const li = document.createElement("li");
  li.className = "hp-notice-empty";
  li.textContent = text;
  box.append(li);
}

async function loadHomeNotices() {
  const box = $("homeNoticeList");

  try {
    const res = await fetch("/api/public-notices");
    const list = await res.json();

    box.innerHTML = "";

    if (list.length === 0) {
      addNoticeLine(box, "No notices right now.");
      return;
    }

    const weekAgo = Date.now() - 7 * 24 * 60 * 60 * 1000;

    for (let i = 0; i < list.length && i < 3; i++) {
      const n = list[i];
      const li = document.createElement("li");
      const date = new Date(n.date);

   
      if (date.getTime() >= weekAgo) {
        const badge = document.createElement("span");
        badge.className = "hp-new";
        badge.textContent = "New";
        li.append(badge);
      }

      const title = document.createElement("span");
      title.className = "hp-notice-title";
      title.textContent = n.title;
      li.append(title);

      const dateText = document.createElement("span");
      dateText.className = "hp-notice-date";
      dateText.textContent = "📅 " + date.toLocaleDateString("en-GB", { day: "2-digit", month: "short", year: "numeric" });
      li.append(dateText);

      box.append(li);
    }

  } catch (err) {
    box.innerHTML = "";
    addNoticeLine(box, "Could not load notices.");
  }
}


const loginTabs = document.querySelectorAll(".lp-tab");
for (let i = 0; i < loginTabs.length; i++) {
  loginTabs[i].addEventListener("click", function () {
    setLoginRole(loginTabs[i].dataset.role);
  });
}


const menuLinks = document.querySelectorAll("#hpNav a");
for (let i = 0; i < menuLinks.length; i++) {
  menuLinks[i].addEventListener("click", function () {
    $("hpNav").classList.remove("open");
    for (let j = 0; j < menuLinks.length; j++) {
      menuLinks[j].classList.remove("active");
    }
    menuLinks[i].classList.add("active");
  });
}


window.addEventListener("popstate", function () {
  if (location.hash === "#login") {
    document.body.classList.add("show-login");
  } else {
    leaveLogin();
  }
});



setLoginRole("student");
clearLoginFields();

window.addEventListener("load", function () {
  setTimeout(function () {
    if ($("username").hasAttribute("readonly")) {
      $("username").value = "";
    }
    if ($("password").hasAttribute("readonly")) {
      $("password").value = "";
    }
  }, 300);
});

if (location.hash === "#login") {
  document.body.classList.add("show-login");
}

loadHomeNotices();
