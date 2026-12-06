// students.js - student form-এর নতুন field, class বাছাই, আর class-এর suggestion

// form থেকে নতুন field গুলো নিয়ে student object-এ বসায়
// (index.html-এর studentForm submit থেকে call হয়)
function addExtraFields(student) {
  student.section = $("section").value.trim();
  student.gender = $("gender").value;
  student.dateOfBirth = $("dateOfBirth").value;
  student.bloodGroup = $("bloodGroup").value;
  student.phone = $("studentPhone").value.trim();
  student.address = $("address").value.trim();
  student.group = $("studentGroup").value.trim();
  student.nameBangla = $("nameBangla").value.trim();
  student.religion = $("religion").value;

  student.guardianInfo = {
    fatherName: $("fatherName").value.trim(),
    motherName: $("motherName").value.trim(),
    relation: $("guardianRelation").value,
    phone: $("guardianPhone").value.trim(),
    occupation: $("guardianOccupation").value.trim()
  };
}

// Edit চাপলে নতুন field গুলোতে পুরনো তথ্য বসায়
function fillExtraFields(s) {
  $("section").value = (s.section || "").toUpperCase();
  $("gender").value = s.gender || "";
  $("dateOfBirth").value = s.dateOfBirth || "";
  $("bloodGroup").value = s.bloodGroup || "";
  $("studentPhone").value = s.phone || "";
  $("address").value = s.address || "";
  $("studentGroup").value = s.group || "";
  $("nameBangla").value = s.nameBangla || "";
  $("religion").value = s.religion || "";

  let g = s.guardianInfo;
  if (!g) {
    g = {};
  }

  $("fatherName").value = g.fatherName || "";
  $("motherName").value = g.motherName || "";
  $("guardianRelation").value = g.relation || "Father";
  $("guardianPhone").value = g.phone || "";
  $("guardianOccupation").value = g.occupation || "";
}

// "Class Six" + "A" -> "Class Six (A)"
function classWithSection(s) {
  if (s.section) {
    return s.class + " (" + s.section + ")";
  }
  return s.class;
}

// student list-এ বাছাই করা class-এর student কিনা
function matchesClassFilter(s) {
  const chosen = $("classFilter").value;

  if (chosen === "") {
    return true; // "All classes"
  }

  return String(s.class).toLowerCase() === chosen.toLowerCase();
}

// class-এর dropdown আর form-এর class suggestion ভরা
async function fillStudentTools() {
  if (!isAdmin()) {
    return;
  }

  try {
    const classList = await api(API + "/classes");

    // 1. student list-এর class বাছাই
    const filter = $("classFilter");
    const oldValue = filter.value;

    filter.innerHTML = "";
    filter.add(new Option("All classes", ""));

    for (let i = 0; i < classList.length; i++) {
      const c = classList[i];
      filter.add(new Option(c.name + " (" + c.students + ")", c.name));
    }

    filter.value = oldValue;
    if (filter.value !== oldValue) {
      filter.value = "";
    }

    // 2. class লেখার সময় suggestion (datalist)
    const options = $("classOptions");
    options.innerHTML = "";

    for (let i = 0; i < classList.length; i++) {
      const option = document.createElement("option");
      option.value = classList[i].name;
      options.append(option);
    }

    // 3. group-এর suggestion (Science, Humanities ...)
    const groupList = await api(API + "/groups");
    fillDatalist("groupOptions", groupList);

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

// datalist ভরা (একই নাম একবারই)
function fillDatalist(listId, items) {
  const list = $(listId);
  list.innerHTML = "";
  const seen = [];

  for (let i = 0; i < items.length; i++) {
    if (!seen.includes(items[i].name)) {
      seen.push(items[i].name);
      const option = document.createElement("option");
      option.value = items[i].name;
      list.append(option);
    }
  }
}

$("classFilter").addEventListener("change", renderStudents);
