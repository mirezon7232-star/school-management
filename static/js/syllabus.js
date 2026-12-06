// syllabus.js - Syllabus (admin যোগ করে, student নিজের class-এরটা দেখে)

async function loadSyllabus() {
  if (isAdmin()) {
    try {
      await fillClassDropdown("syClass", "");
      await fillSyllabusSubjects();
      fillSyllabusExams();
      showSyllabusList();
    } catch (err) {
      showMessage("dashMessage", err.message, "error");
    }
  } else {
    showMySyllabus();
  }
}

// class বাছাই করলে সেই class-এর subject
async function fillSyllabusSubjects() {
  const className = $("syClass").value;
  const select = $("sySubject");
  select.innerHTML = "";

  if (className === "") {
    return;
  }

  const list = await api(API + "/subjects?class=" + encodeURIComponent(className));

  if (list.length === 0) {
    select.add(new Option("Add subjects to this class first", ""));
    return;
  }

  for (let i = 0; i < list.length; i++) {
    // একই নাম দুই group-এ থাকতে পারে, তাই একবারই দেখাই
    let already = false;
    for (let j = 0; j < select.options.length; j++) {
      if (select.options[j].value === list[i].name) {
        already = true;
      }
    }
    if (!already) {
      select.add(new Option(list[i].name, list[i].name));
    }
  }
}

function fillSyllabusExams() {
  const select = $("syExam");
  const oldValue = select.value;

  select.innerHTML = "";
  select.add(new Option("Whole year", "0"));
  for (let i = 0; i < examList.length; i++) { // examList আছে exam_setup.js-এ
    select.add(new Option(examList[i].name + " " + examList[i].year, examList[i].id));
  }

  select.value = oldValue;
  if (select.selectedIndex === -1) {
    select.selectedIndex = 0;
  }
}

// syllabus দেখানো: subject অনুযায়ী card
function drawSyllabus(list, box, canDelete) {
  box.innerHTML = "";

  if (list.length === 0) {
    box.append(makeElement("p", "muted", "No syllabus yet."));
    return;
  }

  for (let i = 0; i < list.length; i++) {
    const item = list[i];
    const card = makeElement("div", "syllabus-card");

    const head = makeElement("div", "syllabus-card-head");
    head.append(makeElement("strong", "", item.subject));
    head.append(makeElement("span", "tag due-soft", item.examName));
    if (canDelete) {
      head.append(makeElement("span", "muted", item.class));
    }
    card.append(head);

    // প্রতি লাইনে একটা topic
    const ul = makeElement("ul", "syllabus-topics");
    const lines = item.topics.split("\n");
    for (let j = 0; j < lines.length; j++) {
      if (lines[j].trim() !== "") {
        ul.append(makeElement("li", "", lines[j].trim()));
      }
    }
    card.append(ul);

    const foot = makeElement("div", "syllabus-foot", "Added " + item.addedOn + " by " + item.addedBy);
    if (canDelete) {
      foot.append(actionButton("Remove", function () { removeSyllabus(item); }, true));
    }
    card.append(foot);

    box.append(card);
  }
}

async function showSyllabusList() {
  try {
    const list = await api(API + "/syllabus?class=" + encodeURIComponent($("syClass").value));
    drawSyllabus(list, $("syllabusList"), true);
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function showMySyllabus() {
  try {
    const list = await api(API + "/syllabus");
    drawSyllabus(list, $("mySyllabusList"), false);
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function removeSyllabus(item) {
  if (!confirm("Remove the " + item.subject + " syllabus (" + item.examName + ")?")) {
    return;
  }

  try {
    await api(API + "/syllabus?id=" + item.id, { method: "DELETE" });
    showSyllabusList();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

$("syllabusForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  try {
    await api(API + "/syllabus", jsonRequest("POST", {
      class: $("syClass").value,
      subject: $("sySubject").value,
      examId: Number($("syExam").value),
      topics: $("syTopics").value
    }));

    showMessage("dashMessage", "Syllabus saved.");
    $("syTopics").value = "";
    showSyllabusList();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

$("syClass").addEventListener("change", async function () {
  await fillSyllabusSubjects();
  showSyllabusList();
});

// ---------- student: নিজের class routine ----------

async function loadMyRoutine() {
  if (isAdmin()) {
    return;
  }

  try {
    const list = await api(API + "/my-routine");
    drawWeekGrid(list, true, "myWeekGrid"); // teacher_schedule.js-এ আছে
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}
