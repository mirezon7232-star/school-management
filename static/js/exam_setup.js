// exam_setup.js - Exam তৈরি/publish আর Grade system

let examList = [];
let currentGrades = []; 


const BD_DEFAULT_GRADES = [
  { minPercent: 80, grade: "A+", point: 5 },
  { minPercent: 70, grade: "A", point: 4 },
  { minPercent: 60, grade: "A-", point: 3.5 },
  { minPercent: 50, grade: "B", point: 3 },
  { minPercent: 40, grade: "C", point: 2 },
  { minPercent: 33, grade: "D", point: 1 },
  { minPercent: 0, grade: "F", point: 0 }
];

async function loadExamParts() {
  try {
    await loadGradeSystem();
    await loadExams();

    if (isAdmin()) {
      loadSubjects();
      fillMarksSelects();
      fillResultSelects();
    }
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

// ---------- Exam ----------

async function loadExams() {
  examList = await api(API + "/exams");

  fillExamSelect("mkExam");
  fillExamSelect("rsExam");
  fillExamSelect("myExam");

  if (isAdmin()) {
    if ($("exYear").value === "") {
      $("exYear").value = new Date().getFullYear();
    }
    drawExamTable();
  } else {
    showMyResult();
  }
}

function fillExamSelect(selectId) {
  const select = $(selectId);
  const oldValue = select.value;

  select.innerHTML = "";

  if (examList.length === 0) {
    select.add(new Option("No exams yet", ""));
    return;
  }

  for (let i = 0; i < examList.length; i++) {
    const e = examList[i];
    select.add(new Option(e.name + " " + e.year, e.id));
  }

  select.value = oldValue;
  
  if (select.selectedIndex === -1) {
    select.selectedIndex = 0;
  }
}

function drawExamTable() {
  setHead("examHead", ["EXAM", "YEAR", "STARTS", "RESULT", "ACTION"]);
  const body = $("examTable");
  body.innerHTML = "";

  if (examList.length === 0) {
    body.append(emptyRow(5, "No exams yet. Create one above."));
    return;
  }

  for (let i = 0; i < examList.length; i++) {
    const e = examList[i];
    const tr = textRow([e.name, e.year, e.startDate || "-"]);

    const statusCell = document.createElement("td");
    if (e.published) {
      statusCell.append(makeElement("span", "tag paid", "Published"));
    } else {
      statusCell.append(makeElement("span", "tag due", "Not published"));
    }
    tr.append(statusCell);

    const actionCell = document.createElement("td");
    if (e.published) {
      actionCell.append(actionButton("Hide result", function () { publishExam(e, false); }));
    } else {
      actionCell.append(actionButton("Publish", function () { publishExam(e, true); }));
    }
    actionCell.append(actionButton("Delete", function () { deleteExam(e); }, true));
    tr.append(actionCell);

    body.append(tr);
  }
}

async function publishExam(e, published) {
  let question = "Publish " + e.name + " " + e.year + "? Students will see their results.";
  if (!published) {
    question = "Hide the results of " + e.name + " " + e.year + " from students?";
  }
  if (!confirm(question)) {
    return;
  }

  try {
    await api(API + "/exam/publish?id=" + e.id, jsonRequest("POST", { published: published }));
    if (published) {
      showMessage("dashMessage", "Results published.");
    } else {
      showMessage("dashMessage", "Results hidden.");
    }
    loadExams();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function deleteExam(e) {
  if (!confirm("Delete " + e.name + " " + e.year + "? All marks of this exam will be deleted too.")) {
    return;
  }

  try {
    await api(API + "/exams?id=" + e.id, { method: "DELETE" });
    showMessage("dashMessage", "Exam deleted.");
    loadExams();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

$("examForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  try {
    await api(API + "/exams", jsonRequest("POST", {
      name: $("exName").value.trim(),
      year: Number($("exYear").value),
      startDate: $("exStart").value
    }));

    showMessage("dashMessage", "Exam created.");
    $("exName").value = "";
    $("exStart").value = "";
    loadExams();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

// ---------- Grade system ----------

async function loadGradeSystem() {
  currentGrades = await api(API + "/grades");

  if (isAdmin()) {
    drawGradeTable(currentGrades);
  }
}


function gradeOf(marks, fullMarks) {
  const percent = marks * 100 / fullMarks;

  for (let i = 0; i < currentGrades.length; i++) {
    if (percent >= currentGrades[i].minPercent) {
      return currentGrades[i];
    }
  }
  return { grade: "F", point: 0 };
}


function drawGradeTable(rules) {
  const body = $("gradeTable");
  body.innerHTML = "";

  for (let i = 0; i < rules.length; i++) {
    const tr = document.createElement("tr");
    tr.className = "grade-row";

    const minInput = makeElement("input", "grade-min");
    minInput.type = "number";
    minInput.min = "0";
    minInput.max = "100";
    minInput.value = rules[i].minPercent;
    minInput.setAttribute("aria-label", "From percent");

    const gradeInput = makeElement("input", "grade-name");
    gradeInput.maxLength = 5;
    gradeInput.value = rules[i].grade;
    gradeInput.setAttribute("aria-label", "Grade");

    const pointInput = makeElement("input", "grade-point");
    pointInput.type = "number";
    pointInput.min = "0";
    pointInput.max = "5";
    pointInput.step = "0.25";
    pointInput.value = rules[i].point;
    pointInput.setAttribute("aria-label", "Point");

    const td1 = document.createElement("td");
    td1.append(minInput);
    const td2 = document.createElement("td");
    td2.append(gradeInput);
    const td3 = document.createElement("td");
    td3.append(pointInput);
    const td4 = document.createElement("td");
    td4.append(actionButton("Remove", function () { tr.remove(); }, true));

    tr.append(td1, td2, td3, td4);
    body.append(tr);
  }
}


function readGradeTable() {
  const rules = [];
  const rows = document.querySelectorAll("#gradeTable .grade-row");

  for (let i = 0; i < rows.length; i++) {
    rules.push({
      minPercent: Number(rows[i].querySelector(".grade-min").value),
      grade: rows[i].querySelector(".grade-name").value.trim(),
      point: Number(rows[i].querySelector(".grade-point").value)
    });
  }
  return rules;
}

$("gradeAdd").addEventListener("click", function () {
  const rules = readGradeTable();
  rules.push({ minPercent: 0, grade: "", point: 0 });
  drawGradeTable(rules);
});

$("gradeDefault").addEventListener("click", function () {
  drawGradeTable(BD_DEFAULT_GRADES);
  showMessage("dashMessage", "Bangladesh grades filled in. Press Save to use them.");
});

$("gradeSave").addEventListener("click", async function () {
  try {
    currentGrades = await api(API + "/grades", jsonRequest("PUT", readGradeTable()));
    drawGradeTable(currentGrades);
    showMessage("dashMessage", "Grade system saved.");
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});
