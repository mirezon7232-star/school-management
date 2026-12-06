// library.js - বইয়ের তালিকা, বই দেওয়া/ফেরত, জরিমানা

// টাকা দেখানো: 1200 -> ৳1,200
function taka(amount) {
  return "৳" + Number(amount).toLocaleString("en-IN");
}

let bookList = [];
let libraryRules = null;

async function loadLibrary() {
  try {
    bookList = await api(API + "/books");
    libraryRules = await api(API + "/library/settings");
    showBooks();

    if (isAdmin()) {
      fillIssueSelects();
      showLibraryRules();
      showIssues();
    } else {
      showMyLibrary();
    }

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

// ---------- Book list ----------

function showBooks() {
  const admin = isAdmin();
  const head = ["TITLE", "AUTHOR", "CATEGORY", "SHELF", "AVAILABLE"];
  if (admin) {
    head.push("ACTION");
  }
  setHead("bookHead", head);

  const body = $("bookTable");
  body.innerHTML = "";

  const search = $("bookSearch").value.trim().toLowerCase();
  let shown = 0;

  for (let i = 0; i < bookList.length; i++) {
    const b = bookList[i];

    const allText = (b.title + " " + b.author + " " + b.category).toLowerCase();
    if (search !== "" && !allText.includes(search)) {
      continue;
    }

    const tr = textRow([b.title, b.author || "-", b.category || "-", b.shelf || "-"]);

    const availableCell = document.createElement("td");
    if (b.available > 0) {
      availableCell.append(makeElement("span", "tag paid", b.available + " of " + b.copies));
    } else {
      availableCell.append(makeElement("span", "tag due", "All out"));
    }
    tr.append(availableCell);

    if (admin) {
      const td = document.createElement("td");
      td.append(actionButton("Remove", function () { removeBook(b); }, true));
      tr.append(td);
    }

    body.append(tr);
    shown++;
  }

  if (shown === 0) {
    if (bookList.length === 0) {
      body.append(emptyRow(head.length, "No books yet."));
    } else {
      body.append(emptyRow(head.length, "No book matches your search."));
    }
  }
}

async function removeBook(b) {
  if (!confirm("Remove '" + b.title + "' from the library?")) {
    return;
  }

  try {
    await api(API + "/books?id=" + b.id, { method: "DELETE" });
    loadLibrary();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

$("bookForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  try {
    await api(API + "/books", jsonRequest("POST", {
      title: $("bkTitle").value.trim(),
      author: $("bkAuthor").value.trim(),
      category: $("bkCategory").value.trim(),
      isbn: $("bkIsbn").value.trim(),
      shelf: $("bkShelf").value.trim(),
      copies: Number($("bkCopies").value)
    }));

    $("bookForm").reset();
    showMessage("dashMessage", "Book added.");
    loadLibrary();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

$("bookSearch").addEventListener("input", showBooks);

// ---------- Issue / Return ----------

function fillIssueSelects() {
  // শুধু যে বইয়ের কপি আছে
  const bookSelect = $("isBook");
  bookSelect.innerHTML = "";
  bookSelect.add(new Option("Choose a book", ""));
  for (let i = 0; i < bookList.length; i++) {
    if (bookList[i].available > 0) {
      bookSelect.add(new Option(bookList[i].title + " (" + bookList[i].available + " left)", bookList[i].id));
    }
  }

  const studentSelect = $("isStudent");
  const oldStudent = studentSelect.value;
  studentSelect.innerHTML = "";
  studentSelect.add(new Option("Choose a student", ""));
  for (let i = 0; i < students.length; i++) {
    const s = students[i];
    studentSelect.add(new Option(s.name + " - " + classWithSection(s) + " - roll " + s.roll, s.id));
  }
  studentSelect.value = oldStudent;
  if (studentSelect.selectedIndex === -1) {
    studentSelect.selectedIndex = 0;
  }

  fillTeacherSelect("isTeacher", ""); // teacher_schedule.js-এ আছে
}

function showLibraryRules() {
  $("lsDays").value = libraryRules.loanDays;
  $("lsFine").value = libraryRules.finePerDay;
  $("lsMax").value = libraryRules.maxBooks;

  $("libraryRules").textContent = "A book is given for " + libraryRules.loanDays + " days. Fine for each late day: " +
    taka(libraryRules.finePerDay) + ". One person can hold " + libraryRules.maxBooks + " books.";
}

async function showIssues() {
  try {
    const status = $("issueStatus").value;
    const list = await api(API + "/library/issues?status=" + status);

    setHead("issueHead", ["BOOK", "BORROWER", "ISSUED", "DUE", "RETURNED", "FINE", "ACTION"]);
    const body = $("issueTable");
    body.innerHTML = "";

    if (list.length === 0) {
      body.append(emptyRow(7, "Nothing here."));
      return;
    }

    for (let i = 0; i < list.length; i++) {
      const is = list[i];
      const tr = textRow([is.bookTitle, is.borrowerName, is.issueDate, is.dueDate, is.returnDate || "-"]);

      // জরিমানা
      const fineCell = document.createElement("td");
      if (is.currentFine > 0) {
        let text = taka(is.currentFine);
        if (is.returnDate === "") {
          text = text + " so far";
        } else if (is.finePaid) {
          text = text + " paid";
        }
        if (is.finePaid) {
          fineCell.append(makeElement("span", "tag paid", text));
        } else {
          fineCell.append(makeElement("span", "tag due", text));
        }
      } else if (is.returnDate !== "" && is.finePaid && is.fine === 0 && is.dueDate < is.returnDate) {
        fineCell.textContent = "Waived";
      } else {
        fineCell.textContent = "-";
      }
      tr.append(fineCell);

      // কী করা যায়
      const actionCell = document.createElement("td");
      if (is.returnDate === "") {
        actionCell.append(actionButton("Return", function () { returnBook(is); }));
      } else if (is.fine > 0 && !is.finePaid) {
        actionCell.append(actionButton("Fine paid", function () { settleFine(is, "paid"); }));
        actionCell.append(actionButton("Waive", function () { settleFine(is, "waive"); }, true));
      } else {
        actionCell.textContent = "-";
      }
      tr.append(actionCell);

      if (is.overdue) {
        tr.className = "row-absent";
      }

      body.append(tr);
    }

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function returnBook(is) {
  let question = "Take back '" + is.bookTitle + "' from " + is.borrowerName + "?";
  if (is.currentFine > 0) {
    question = question + " It is late, the fine will be " + taka(is.currentFine) + ".";
  }
  if (!confirm(question)) {
    return;
  }

  try {
    const result = await api(API + "/library/return?id=" + is.id, { method: "POST" });

    if (result.fine > 0) {
      showMessage("dashMessage", "Book returned. Fine: " + taka(result.fine) + ". Mark it paid when you get the money.");
    } else {
      showMessage("dashMessage", "Book returned on time. No fine.");
    }
    loadLibrary();

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

async function settleFine(is, action) {
  let question = "Mark the fine of " + taka(is.fine) + " as paid by " + is.borrowerName + "?";
  if (action === "waive") {
    question = "Forgive (waive) the fine of " + taka(is.fine) + " for " + is.borrowerName + "?";
  }
  if (!confirm(question)) {
    return;
  }

  try {
    await api(API + "/library/fine?id=" + is.id, jsonRequest("POST", { action: action }));
    if (action === "paid") {
      showMessage("dashMessage", "Fine collected.");
    } else {
      showMessage("dashMessage", "Fine waived.");
    }
    showIssues();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}

$("isType").addEventListener("change", function () {
  const isStudent = $("isType").value === "student";
  if (isStudent) {
    $("isStudentBox").style.display = "";
    $("isTeacherBox").style.display = "none";
  } else {
    $("isStudentBox").style.display = "none";
    $("isTeacherBox").style.display = "";
  }
});

$("issueForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  const body = {
    bookId: Number($("isBook").value),
    borrowerType: $("isType").value
  };
  if (body.borrowerType === "student") {
    body.studentId = Number($("isStudent").value);
  } else {
    body.username = $("isTeacher").value;
  }

  try {
    const issued = await api(API + "/library/issue", jsonRequest("POST", body));
    showMessage("dashMessage", "'" + issued.bookTitle + "' given to " + issued.borrowerName + ". Return by " + issued.dueDate + ".");
    loadLibrary();
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

$("issueStatus").addEventListener("change", showIssues);

$("librarySettingsForm").addEventListener("submit", async function (e) {
  e.preventDefault();

  try {
    libraryRules = await api(API + "/library/settings", jsonRequest("PUT", {
      loanDays: Number($("lsDays").value),
      finePerDay: Number($("lsFine").value),
      maxBooks: Number($("lsMax").value)
    }));
    showLibraryRules();
    showMessage("dashMessage", "Library rules saved.");
  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
});

// ---------- Student: নিজের বই ----------

async function showMyLibrary() {
  try {
    const data = await api(API + "/my-library");

    $("myLibraryRules").textContent = "You can keep a book for " + data.settings.loanDays +
      " days. Late fine: " + taka(data.settings.finePerDay) + " a day.";

    setHead("myLibHead", ["BOOK", "TAKEN", "RETURN BY", "RETURNED", "FINE"]);
    const body = $("myLibTable");
    body.innerHTML = "";

    if (data.issues.length === 0) {
      body.append(emptyRow(5, "You have not borrowed any books."));
      return;
    }

    for (let i = 0; i < data.issues.length; i++) {
      const is = data.issues[i];
      const tr = textRow([is.bookTitle, is.issueDate, is.dueDate, is.returnDate || "Not yet"]);

      const fineCell = document.createElement("td");
      if (is.currentFine > 0) {
        if (is.finePaid) {
          fineCell.append(makeElement("span", "tag paid", taka(is.currentFine) + " paid"));
        } else {
          fineCell.append(makeElement("span", "tag due", taka(is.currentFine) + " to pay"));
        }
      } else {
        fineCell.textContent = "-";
      }
      tr.append(fineCell);

      if (is.overdue) {
        tr.className = "row-absent";
      }
      body.append(tr);
    }

  } catch (err) {
    showMessage("dashMessage", err.message, "error");
  }
}
