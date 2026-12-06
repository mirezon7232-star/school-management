// login.js - login, logout, আর page খুললে আগের login আছে কিনা দেখা
// (এই file সবার শেষে load হয়)

// Login button চাপলে
$("loginForm").addEventListener("submit", async function (event) {
  event.preventDefault(); // page যেন reload না হয়

  const button = $("loginButton");
  button.disabled = true;
  button.textContent = "Signing in…";

  try {
    currentUser = await api(API + "/login", jsonRequest("POST", {
      username: $("username").value,
      password: $("password").value,
      role: loginRole // Student / Teacher / Admin tab (home.js)
    }));

    $("loginForm").reset();
    hidePassword();
    await enterDashboard();

  } catch (err) {
    showMessage("loginMessage", err.message, "error");
  }

  button.disabled = false;
  button.textContent = LOGIN_TEXT[loginRole].button;
});

// website লুকিয়ে dashboard দেখানো
function showDashboard() {
  let label = "Student";
  if (isAdmin() && currentUser.owner) {
    label = "Admin";
  } else if (isAdmin()) {
    label = "Teacher";
  }

  document.body.classList.remove("show-login");
  $("publicSite").style.display = "none";
  $("dashboard").style.display = "block";
  history.replaceState(null, "", location.pathname);
  window.scrollTo(0, 0);

  // is-admin থাকলে admin-only অংশ দেখা যায় (main.css)
  if (isAdmin()) {
    document.body.classList.add("is-admin");
  } else {
    document.body.classList.remove("is-admin");
  }

  $("welcomeUser").textContent = currentUser.name;
  $("roleLabel").textContent = label;

  if (isAdmin()) {
    $("tableHint").textContent = "You can add, edit and delete students here.";
  } else {
    $("tableHint").textContent = "You can see every student's name and roll. Only teachers can make changes.";
  }

  hideCreds();

  buildMenu();      // ⋮ menu আর option button (menu.js)
  openPage("home"); // প্রথমে আমার ছবি আর তথ্য
}

async function enterDashboard() {
  showDashboard();
  await loadStudents();
  await loadTeachers();
  renderProfile(); // student/teacher list আসার পরে তথ্য দেখাই (menu.js)
}

async function logout() {
  try {
    await api(API + "/logout", { method: "POST" });
  } catch (err) {
    // logout না হলেও নিচের কাজ করি
  }

  currentUser = null;
  students = [];
  teachers = [];

  hideCreds();
  document.body.classList.remove("is-admin");

  $("dashboard").style.display = "none";
  $("publicSite").style.display = "";

  $("loginForm").reset();
  hidePassword();

  goLogin(); // logout-এর পরে login page
}

// page খুললে: আগে login করা থাকলে সরাসরি dashboard
window.addEventListener("load", async function () {
  try {
    currentUser = await api(API + "/me");
    await enterDashboard();
  } catch (err) {
    // login করা নেই, website-ই থাকবে
  }
});
