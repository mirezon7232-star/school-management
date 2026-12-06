// teacher_form.js - teacher form-এর বাড়তি তথ্য আর teacher edit

// .teacher-only = শুধু teacher দেখবে (main admin না), যেমন "আজকের class"
function showRoleParts() {
  const isTeacher = isAdmin() && !currentUser.owner;

  const teacherParts = document.querySelectorAll(".teacher-only");
  for (let i = 0; i < teacherParts.length; i++) {
    if (isTeacher) {
      teacherParts[i].style.display = "";
    } else {
      teacherParts[i].style.display = "none";
    }
  }
}

// form থেকে বাড়তি তথ্য নিয়ে teacher object-এ বসায়
function addTeacherDetails(teacher) {
  teacher.details = {
    nameBangla: $("tNameBangla").value.trim(),
    designation: $("tDesignation").value,
    phone: $("tPhone").value.trim(),
    email: $("tEmail").value.trim(),
    gender: $("tGender").value,
    dateOfBirth: $("tDob").value,
    bloodGroup: $("tBlood").value,
    qualification: $("tQualification").value.trim(),
    joiningDate: $("tJoining").value,
    address: $("tAddress").value.trim()
  };
  return teacher;
}

function isEditingTeacher() {
  return $("tEditUsername").value !== "";
}

// username আর password-এর ঘর দেখানো বা লুকানো (edit-এর সময় লাগে না)
function showLoginFields(show) {
  let display = "none";
  if (show) {
    display = "";
  }
  $("tUser").closest(".field").style.display = display;
  $("tPass").closest(".field").style.display = display;
  $("tUser").required = show;
  $("tPass").required = show;
}

// Edit চাপলে form-এ পুরনো তথ্য বসাই
async function editTeacher(t) {
  try {
    const p = await api(API + "/teacher/profile?username=" + encodeURIComponent(t.username));
    const d = p.details;

    $("tEditUsername").value = t.username;
    $("tName").value = p.name;
    $("tSubject").value = p.subject || "";
    $("tNameBangla").value = d.nameBangla || "";
    $("tDesignation").value = d.designation || "Assistant Teacher";
    $("tPhone").value = d.phone || "";
    $("tEmail").value = d.email || "";
    $("tGender").value = d.gender || "";
    $("tDob").value = d.dateOfBirth || "";
    $("tBlood").value = d.bloodGroup || "";
    $("tQualification").value = d.qualification || "";
    $("tJoining").value = d.joiningDate || "";
    $("tAddress").value = d.address || "";

    showLoginFields(false);
    $("tSaveButton").textContent = "Update teacher";
    $("tCancelEdit").style.display = "";
    $("teacherForm").scrollIntoView({ behavior: "smooth" });

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function saveTeacherEdit() {
  const username = $("tEditUsername").value;

  const teacher = addTeacherDetails({
    name: $("tName").value.trim(),
    subject: $("tSubject").value.trim()
  });

  try {
    await api(API + "/teacher?username=" + encodeURIComponent(username), jsonRequest("PUT", teacher));
    showMessage("dashMessage", "Teacher updated.");
    cancelTeacherEdit();
    await loadTeachers();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

function cancelTeacherEdit() {
  $("teacherForm").reset();
  $("tEditUsername").value = "";
  showLoginFields(true);
  $("tSaveButton").textContent = "Add teacher";
  $("tCancelEdit").style.display = "none";
}
