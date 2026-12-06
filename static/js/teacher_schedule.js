// teacher_schedule.js - সপ্তাহের class routine

const SCHOOL_DAYS = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday"];
let scheduleFirstLoad = true;

// এখন যে routine দেখা যাচ্ছে (print করতে লাগে)
let currentRoutine = [];
let currentRoutineTitle = "";
let currentRoutineIsClass = false;

// teachers list দিয়ে dropdown ভরা
function fillTeacherSelect(selectId, firstText) {
  const select = $(selectId);
  const oldValue = select.value;

  select.innerHTML = "";
  if (firstText !== "") {
    select.add(new Option(firstText, ""));
  }

  for (let i = 0; i < teachers.length; i++) {
    select.add(new Option(teachers[i].name, teachers[i].username));
  }

  select.value = oldValue;
  // আগের বাছাই না থাকলে (selectedIndex = -1) প্রথমটা বাছাই করি
  if (select.selectedIndex === -1 && select.options.length > 0) {
    select.selectedIndex = 0;
  }
}

async function loadSchedule() {
  if (!isAdmin()) {
    return;
  }

  fillTeacherSelect("scheduleTeacher", "All teachers");
  fillTeacherSelect("pdTeacher", "");

  // teacher প্রথমবার খুললে নিজের routine দেখাই
  if (scheduleFirstLoad && !currentUser.owner) {
    $("scheduleTeacher").value = currentUser.username;
    $("pdTeacher").value = currentUser.username;
  }
  scheduleFirstLoad = false;

  showMyToday();

  try {
    // class-এর dropdown ভরতে সবার routine একবার আনি
    const allPeriods = await api(API + "/schedule");
    fillRoutineClassSelect(allPeriods);

    const chosenClass = $("scheduleClass").value;
    let list = [];

    if (chosenClass !== "") {
      // class অনুযায়ী routine (value দেখতে "Class Six|A" এর মতো)
      const parts = chosenClass.split("|");
      list = await api(API + "/schedule?class=" + encodeURIComponent(parts[0]) +
        "&section=" + encodeURIComponent(parts[1]));

      currentRoutineTitle = "Class routine: " + classLabel(parts[0], parts[1]);
      currentRoutineIsClass = true;
      drawWeekGrid(list, true);
    } else {
      const username = $("scheduleTeacher").value;
      list = await api(API + "/schedule?username=" + encodeURIComponent(username));

      if (username === "") {
        currentRoutineTitle = "Routine of all teachers";
      } else {
        currentRoutineTitle = "Teacher routine: " + $("scheduleTeacher").selectedOptions[0].text;
      }
      currentRoutineIsClass = false;
      drawWeekGrid(list, username === "");
    }

    currentRoutine = list;
    $("routineTitle").textContent = currentRoutineTitle + " (" + list.length + " classes a week)";

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

// পাঁচ দিনের পাঁচটা কলাম, প্রতিটায় সেদিনের class গুলো
// boxId দিলে অন্য জায়গায় আঁকে (student-এর routine-এর জন্য)
function drawWeekGrid(list, showTeacherName, boxId) {
  if (!boxId) {
    boxId = "weekGrid";
  }
  const grid = $(boxId);
  grid.innerHTML = "";

  for (let d = 0; d < SCHOOL_DAYS.length; d++) {
    const day = SCHOOL_DAYS[d];

    const column = makeElement("div", "day-column");
    column.append(makeElement("div", "day-name", day));

    let count = 0;

    for (let i = 0; i < list.length; i++) {
      const p = list[i];
      if (p.day !== day) {
        continue;
      }

      column.append(makePeriodCard(p, showTeacherName));
      count++;
    }

    if (count === 0) {
      column.append(makeElement("div", "day-empty", "No class"));
    }

    grid.append(column);
  }
}

function makePeriodCard(p, showTeacherName) {
  const card = makeElement("div", "period-card");

  let classText = p.class;
  if (p.section) {
    classText = classText + " (" + p.section + ")";
  }

  card.append(makeElement("div", "period-time", p.start + " - " + p.end));
  card.append(makeElement("div", "period-subject", p.subject));

  let place = classText;
  if (p.room) {
    place = place + " · Room " + p.room;
  }
  card.append(makeElement("div", "period-place", place));

  if (showTeacherName) {
    card.append(makeElement("div", "period-teacher", p.teacher));
  }

  // student-রা মুছতে পারবে না
  if (!isAdmin()) {
    return card;
  }

  const removeButton = makeElement("button", "period-remove", "×");
  removeButton.type = "button";
  removeButton.title = "Remove this class";
  removeButton.setAttribute("aria-label", "Remove " + p.subject + " on " + p.day + " at " + p.start);
  removeButton.onclick = function () {
    removePeriod(p);
  };
  card.append(removeButton);

  return card;
}

// login করা teacher-এর আজকের class
async function showMyToday() {
  if (currentUser.owner) {
    return;
  }

  const box = $("myTodayBox");
  const allDays = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];
  const todayName = allDays[new Date().getDay()];

  try {
    const list = await api(API + "/my-schedule");

    box.innerHTML = "";
    box.append(makeElement("strong", "", "Your classes today (" + todayName + ")"));

    let count = 0;
    for (let i = 0; i < list.length; i++) {
      const p = list[i];
      if (p.day === todayName) {
        let text = p.start + " - " + p.end + "  " + p.subject + ", " + p.class;
        if (p.section) {
          text = text + " (" + p.section + ")";
        }
        if (p.room) {
          text = text + ", room " + p.room;
        }
        box.append(makeElement("div", "", text));
        count++;
      }
    }

    if (count === 0) {
      box.append(makeElement("div", "muted", "No classes today."));
    }

  } catch (err) {
    box.textContent = "";
  }
}

async function removePeriod(p) {
  if (!confirm("Remove " + p.subject + " (" + p.class + ") on " + p.day + " at " + p.start + "?")) {
    return;
  }

  try {
    await api(API + "/schedule?id=" + p.id, { method: "DELETE" });
    showMessage("dashMessage", "Class removed from the routine.");
    loadSchedule();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

// teacher বাছাই করলে class বাছাই মুছে দেই, আর উল্টোটাও
$("scheduleTeacher").addEventListener("change", function () {
  $("scheduleClass").value = "";
  loadSchedule();
});

$("scheduleClass").addEventListener("change", function () {
  if ($("scheduleClass").value !== "") {
    $("scheduleTeacher").value = "";
  }
  loadSchedule();
});

// ---------- class অনুযায়ী routine ----------

// "Class Six" + "A" -> "Class Six (A)"
function classLabel(className, section) {
  if (section) {
    return className + " (" + section + ")";
  }
  return className;
}

// routine-এ যত class আছে সেগুলো দিয়ে dropdown ভরা
function fillRoutineClassSelect(allPeriods) {
  const select = $("scheduleClass");
  const oldValue = select.value;

  // একই class দুইবার যেন না আসে
  const seen = [];
  for (let i = 0; i < allPeriods.length; i++) {
    const value = allPeriods[i].class + "|" + allPeriods[i].section;
    if (!seen.includes(value)) {
      seen.push(value);
    }
  }
  seen.sort();

  select.innerHTML = "";
  select.add(new Option("Choose a class", ""));

  for (let i = 0; i < seen.length; i++) {
    const parts = seen[i].split("|");
    select.add(new Option(classLabel(parts[0], parts[1]), seen[i]));
  }

  select.value = oldValue;
  if (select.value !== oldValue) {
    select.value = "";
  }
}

// ---------- routine print ----------
// উপরে সময়ের কলাম, বাম দিকে দিন - স্কুলের নোটিশ বোর্ডের routine-এর মতো

function printRoutine() {
  if (currentRoutine.length === 0) {
    alert("There are no classes in this routine yet.");
    return;
  }

  // সব আলাদা সময় (যেমন "09:00 - 09:45") বের করে সাজাই
  const times = [];
  for (let i = 0; i < currentRoutine.length; i++) {
    const time = currentRoutine[i].start + " - " + currentRoutine[i].end;
    if (!times.includes(time)) {
      times.push(time);
    }
  }
  times.sort();

  const page = makeElement("div", "routine-print");
  page.append(makeElement("h2", "", SCHOOL_NAME));
  page.append(makeElement("h3", "", currentRoutineTitle));

  const table = document.createElement("table");

  // প্রথম লাইন: Day, তারপর সব সময়
  const headRow = document.createElement("tr");
  headRow.append(makeElement("th", "", "Day"));
  for (let t = 0; t < times.length; t++) {
    headRow.append(makeElement("th", "", times[t]));
  }
  table.append(headRow);

  // প্রতিটা দিনের জন্য একটা লাইন
  for (let d = 0; d < SCHOOL_DAYS.length; d++) {
    const row = document.createElement("tr");
    row.append(makeElement("th", "", SCHOOL_DAYS[d]));

    for (let t = 0; t < times.length; t++) {
      const cell = document.createElement("td");

      for (let i = 0; i < currentRoutine.length; i++) {
        const p = currentRoutine[i];
        if (p.day !== SCHOOL_DAYS[d] || p.start + " - " + p.end !== times[t]) {
          continue;
        }

        // class-এর routine-এ teacher-এর নাম, teacher-এর routine-এ class-এর নাম
        let secondLine = classLabel(p.class, p.section);
        if (currentRoutineIsClass) {
          secondLine = p.teacher;
        }
        if (p.room) {
          secondLine = secondLine + ", Room " + p.room;
        }

        const box = makeElement("div", "routine-cell");
        box.append(makeElement("b", "", p.subject));
        box.append(makeElement("div", "", secondLine));
        cell.append(box);
      }

      row.append(cell);
    }

    table.append(row);
  }

  page.append(table);
  page.append(makeElement("p", "routine-date", "Printed on " + todayDate()));

  printElement(page);
}

$("printRoutine").addEventListener("click", printRoutine);

$("periodForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  try {
    await api(API + "/schedule", jsonRequest("POST", {
      username: $("pdTeacher").value,
      day: $("pdDay").value,
      start: $("pdStart").value,
      end: $("pdEnd").value,
      class: $("pdClass").value.trim(),
      section: $("pdSection").value.trim(),
      subject: $("pdSubject").value.trim(),
      room: $("pdRoom").value.trim()
    }));

    showMessage("dashMessage", "Class added to the routine.");

    // পরের period-এর জন্য subject আর room খালি করি, বাকিগুলো থাকুক
    $("pdSubject").value = "";
    $("pdRoom").value = "";

    loadSchedule();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});
