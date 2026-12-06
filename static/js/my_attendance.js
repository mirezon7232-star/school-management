// Student নিজের সব দিনের হাজিরা দেখবে (নতুন তারিখ আগে)

async function loadMyAllAttendance() {
  if (isAdmin()) return;

  try {
    const data = await api(API + "/my-attendance-all");

    $("maPresent").textContent = data.present;
    $("maLate").textContent = data.late;
    $("maAbsent").textContent = data.absent;
    $("maPercent").textContent = data.percent + "%";

    setHead("maHead", ["DATE", "DAY", "STATUS"]);

    const body = $("maTable");
    body.replaceChildren();

    if (data.days.length === 0) {
      body.append(emptyRow(3, "No attendance taken yet."));
      return;
    }

    for (let i = 0; i < data.days.length; i++) {
      const d = data.days[i];
      const tr = textRow([d.date, d.day, ""]);

      // রঙিন লেখা: Present সবুজ, Late হলুদ, Absent লাল
      const tag = document.createElement("span");
      tag.className = "att-tag " + d.status;
      tag.textContent = d.status.charAt(0).toUpperCase() + d.status.slice(1);
      tr.children[2].append(tag);

      body.append(tr);
    }

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}
