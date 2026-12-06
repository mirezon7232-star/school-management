

async function loadClasses() {
  try {
    const list = await api(API + "/classes");
    const body = $("classTable");
    body.innerHTML = "";

    if (isAdmin()) {
      setHead("classHead", ["CLASS", "LEVEL", "STUDENTS", "ACTION"]);
    } else {
      setHead("classHead", ["CLASS", "LEVEL", "STUDENTS"]);
    }

    for (let i = 0; i < list.length; i++) {
      const c = list[i];
      const tr = textRow([c.name, c.level, c.students]);

      if (isAdmin()) {
        const td = document.createElement("td");

        if (c.students === 0) {
          td.append(actionButton("Remove", function () { removeClass(c.name); }, true));
        } else {
          td.textContent = "-";
        }

        tr.append(td);
      }

      body.append(tr);
    }

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function removeClass(name) {
  if (!confirm("Remove " + name + "?")) {
    return;
  }

  try {
    await api(API + "/classes?name=" + encodeURIComponent(name), { method: "DELETE" });
    showMessage("dashMessage", name + " removed.");
    loadDashboardParts();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

$("classForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  try {
    await api(API + "/classes", jsonRequest("POST", {
      name: $("newClassName").value.trim(),
      level: $("classLevel").value
    }));

    $("classForm").reset();
    showMessage("dashMessage", "Class added.");
    loadDashboardParts();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});
