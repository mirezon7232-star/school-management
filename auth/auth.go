package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	CookieName  = "school_session"
	RoleAdmin   = "admin"
	RoleStudent = "student"

	SessionTTL = 8 * time.Hour
)

var (
	ErrInvalidLogin = errors.New("Incorrect username or password")
	ErrExists       = errors.New("This username is already taken")
	ErrNotFound     = errors.New("Account not found")
	ErrProtected    = errors.New("This account cannot be changed here")
)

type InputError struct{ Msg string }

func (e InputError) Error() string { return e.Msg }

type Session struct {
	Username  string `json:"username"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	StudentID int    `json:"studentId,omitempty"`
	Owner     bool   `json:"owner,omitempty"`
}

type TeacherInfo struct {
	Name     string
	Subject  string
	Username string
}

type account struct {
	Session
	subject string
	hash    []byte
	plain   string // admin যেন password দেখতে পারে, তাই আসল password-ও রাখা হয়
}

type sessionEntry struct {
	Session
	expires time.Time
}

var (
	mu        sync.RWMutex
	accounts  = map[string]*account{}
	sessions  = map[string]sessionEntry{}
	dummyHash []byte

	usernameRe = regexp.MustCompile(`^[a-z0-9._-]{3,30}$`)
)

// Admin (owner) account গুলো এখানে লেখা.
// নতুন admin লাগলে এই list-এ একটা লাইন যোগ করো.
var admins = []struct {
	Username string
	Name     string
	Password string
}{
	{"rezon", "Rezon", "rezon7232"},
	{"faisal", "Faisal", "faisal1221"},
}

func Init() error {
	if err := setupJWTSecret(); err != nil {
		return err
	}

	dummy, err := hashPassword("not-a-real-password")
	if err != nil {
		return err
	}

	mu.Lock()
	defer mu.Unlock()

	dummyHash = dummy

	for _, a := range admins {
		hash, err := hashPassword(a.Password)
		if err != nil {
			return err
		}
		accounts[a.Username] = &account{
			Session: Session{Username: a.Username, Name: a.Name, Role: RoleAdmin, Owner: true},
			hash:    hash,
			plain:   a.Password,
		}
	}
	return loadAccounts()
}

// IsAdminName - এই username কি উপরের admin list-এ আছে
func IsAdminName(username string) bool {
	for _, a := range admins {
		if a.Username == username {
			return true
		}
	}
	return false
}

func Login(username, password string) (string, Session, error) {
	username = normalize(username)

	mu.RLock()
	acc := accounts[username]
	hash := dummyHash
	var sess Session
	if acc != nil {
		hash = acc.hash
		sess = acc.Session
	}
	mu.RUnlock()

	err := bcrypt.CompareHashAndPassword(hash, []byte(password))
	// ভুল হলে শুধু error, কোনো সময়ের lock নেই
	if acc == nil || err != nil {
		return "", Session{}, ErrInvalidLogin
	}

	token, err := newToken()
	if err != nil {
		return "", Session{}, err
	}

	mu.Lock()
	sessions[token] = sessionEntry{Session: sess, expires: time.Now().Add(SessionTTL)}
	purgeExpiredLocked()
	mu.Unlock()

	return token, sess, nil
}

func Logout(token string) {
	mu.Lock()
	delete(sessions, token)
	mu.Unlock()
}

func CurrentSession(r *http.Request) (Session, bool) {
	// Authorization header-এ JWT থাকলে সেটা দিয়ে
	if bearerToken(r) != "" {
		return sessionFromJWT(r)
	}

	cookie, err := r.Cookie(CookieName)
	if err != nil {
		return Session{}, false
	}

	mu.RLock()
	defer mu.RUnlock()

	entry, ok := sessions[cookie.Value]
	if !ok || time.Now().After(entry.expires) {
		return Session{}, false
	}
	return entry.Session, true
}

func RequireLogin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := CurrentSession(r); !ok {
			http.Error(w, "Please log in", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := CurrentSession(r)
		if !ok {
			http.Error(w, "Please log in", http.StatusUnauthorized)
			return
		}
		if sess.Role != RoleAdmin {
			http.Error(w, "Admin access required", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func AddTeacher(name, subject, username, password string) error {
	username = normalize(username)

	if !usernameRe.MatchString(username) {
		return InputError{"Username must be 3-30 characters: letters, numbers, dot, dash or underscore"}
	}
	if len(password) < 4 || len(password) > 72 {
		return InputError{"Password must be 4 to 72 characters"}
	}

	hash, err := hashPassword(password)
	if err != nil {
		return err
	}

	mu.Lock()
	defer mu.Unlock()

	if _, exists := accounts[username]; exists {
		return ErrExists
	}

	accounts[username] = &account{
		Session: Session{Username: username, Name: name, Role: RoleAdmin},
		subject: subject,
		hash:    hash,
		plain:   password,
	}
	saveAccounts()
	return nil
}

func Teachers() []TeacherInfo {
	mu.RLock()
	defer mu.RUnlock()

	list := make([]TeacherInfo, 0)
	for _, acc := range accounts {
		if acc.Role == RoleAdmin && !acc.Owner {
			list = append(list, TeacherInfo{Name: acc.Name, Subject: acc.subject, Username: acc.Username})
		}
	}

	sort.Slice(list, func(i, j int) bool {
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
	return list
}

func RemoveTeacher(username string) error {
	username = normalize(username)

	mu.Lock()
	defer mu.Unlock()

	acc, ok := accounts[username]
	if !ok || acc.Role != RoleAdmin {
		return ErrNotFound
	}
	if acc.Owner {
		return ErrProtected
	}

	delete(accounts, username)
	removeSessionsLocked(username)
	saveAccounts()
	return nil
}

// AddStudentAccount - student-এর login বানায়
// username = student-এর নাম (যেমন "Rahim Uddin" -> rahim.uddin)
// password = registration number
func AddStudentAccount(studentID int, name string, regNo string) (string, error) {
	hash, err := hashPassword(regNo)
	if err != nil {
		return "", err
	}

	mu.Lock()
	defer mu.Unlock()

	base := nameToUsername(name)
	username := base

	// একই নামের student থাকলে শেষে 2, 3 ... যোগ হয়
	for i := 2; accounts[username] != nil; i++ {
		username = fmt.Sprintf("%s%d", base, i)
	}

	accounts[username] = &account{
		Session: Session{Username: username, Name: name, Role: RoleStudent, StudentID: studentID},
		hash:    hash,
		plain:   regNo,
	}
	saveAccounts()
	return username, nil
}

// nameToUsername - "Rahim Uddin" -> "rahim.uddin"
func nameToUsername(name string) string {
	name = normalize(name)

	out := ""
	for _, c := range name {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '.' {
			out += string(c)
		}
	}
	out = strings.Trim(out, ".")

	if len(out) > 25 {
		out = out[:25]
	}
	if len(out) < 3 {
		out = "student" // বাংলা নাম হলে
	}
	return out
}

// SetPassword - student বা teacher-এর password বসানো
// (main admin-এর password এখানে বদলানো যায় না)
func SetPassword(username string, password string) error {
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}

	mu.Lock()
	defer mu.Unlock()

	acc, ok := accounts[username]
	if !ok {
		return ErrNotFound
	}
	if acc.Owner {
		return ErrProtected
	}

	acc.hash = hash
	acc.plain = password
	removeSessionsLocked(username)
	saveAccounts()
	return nil
}

func RenameUser(username, name string) {
	mu.Lock()
	defer mu.Unlock()

	if acc, ok := accounts[username]; ok {
		acc.Name = name
		saveAccounts()
	}
	for token, entry := range sessions {
		if entry.Username == username {
			entry.Name = name
			sessions[token] = entry
		}
	}
}

func RemoveUser(username string) {
	mu.Lock()
	defer mu.Unlock()

	if acc, ok := accounts[username]; ok && !acc.Owner {
		delete(accounts, username)
		removeSessionsLocked(username)
		saveAccounts()
	}
}

// normalize - ছোট হাতের অক্ষর, মাঝের space হয় "."
// তাই student "Rahim Uddin" লিখলেও "rahim.uddin" দিয়ে login হয়
func normalize(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), ".")
}

func hashPassword(p string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func removeSessionsLocked(username string) {
	for token, entry := range sessions {
		if entry.Username == username {
			delete(sessions, token)
		}
	}
}

func purgeExpiredLocked() {
	now := time.Now()
	for token, entry := range sessions {
		if now.After(entry.expires) {
			delete(sessions, token)
		}
	}
}

// ChangePassword - নিজের password বদলানো
// আগে পুরনো password মিলিয়ে দেখি, মিললে নতুনটা বসাই
func ChangePassword(username, oldPassword, newPassword string) error {
	if len(newPassword) < 6 || len(newPassword) > 72 {
		return InputError{"New password must be 6 to 72 characters"}
	}

	mu.Lock()
	defer mu.Unlock()

	acc, found := accounts[normalize(username)]
	if !found {
		return ErrNotFound
	}

	// admin-এর password auth/auth.go-র admins list-এ লেখা, এখানে বদলানো যাবে না
	if acc.Owner {
		return ErrProtected
	}

	err := bcrypt.CompareHashAndPassword(acc.hash, []byte(oldPassword))
	if err != nil {
		return ErrInvalidLogin
	}

	newHash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}

	acc.hash = newHash
	acc.plain = newPassword
	saveAccounts()
	return nil
}

// UpdateTeacher - teacher-এর নাম আর subject বদলানো
func UpdateTeacher(username, name, subject string) error {
	mu.Lock()
	defer mu.Unlock()

	acc, found := accounts[normalize(username)]
	if !found || acc.Role != RoleAdmin || acc.Owner {
		return ErrNotFound
	}

	acc.Name = name
	acc.subject = subject
	saveAccounts()
	return nil
}

// RequireOwner - শুধু main admin (rezon, faisal) ঢুকতে পারবে
// যেমন: বেতনের হিসাব সব teacher দেখবে না
func RequireOwner(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := CurrentSession(r)
		if !ok {
			http.Error(w, "Please log in", http.StatusUnauthorized)
			return
		}
		if !sess.Owner {
			http.Error(w, "Only the school owner can do this", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

// ---------- Teacher-এর নাম দিয়ে login ----------

// onlyLetters - "Md. Abdul Malek" -> "mdabdulmalek" (space, dot বাদ)
func onlyLetters(s string) string {
	out := ""
	for _, c := range strings.ToLower(s) {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			out += string(c)
		}
	}
	return out
}

// TeacherUsernameByName - teacher-এর নাম লিখলে তার ভেতরের username (যেমন t001)
func TeacherUsernameByName(name string) (string, bool) {
	key := onlyLetters(name)

	mu.RLock()
	defer mu.RUnlock()

	for _, acc := range accounts {
		if acc.Role == RoleAdmin && !acc.Owner && onlyLetters(acc.Name) == key {
			return acc.Username, true
		}
	}
	return "", false
}

// ---------- Admin-এর জন্য সবার password ----------

type PasswordRow struct {
	Name      string `json:"name"`
	Login     string `json:"login"` // login-এর সময় যা লিখতে হয়
	Role      string `json:"role"`  // Admin, Teacher, Student
	Password  string `json:"password"`
	StudentID int    `json:"studentId,omitempty"`
}

func AllPasswords() []PasswordRow {
	mu.RLock()
	defer mu.RUnlock()

	list := []PasswordRow{}
	for _, acc := range accounts {
		row := PasswordRow{Name: acc.Name, Password: acc.plain, StudentID: acc.StudentID}

		if acc.Owner {
			row.Role = "Admin"
			row.Login = acc.Username
		} else if acc.Role == RoleAdmin {
			row.Role = "Teacher"
			row.Login = acc.Name // teacher নাম দিয়ে login করে
		} else {
			row.Role = "Student"
			row.Login = acc.Username
		}
		list = append(list, row)
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].Role != list[j].Role {
			return list[i].Role < list[j].Role // Admin, Student, Teacher
		}
		return list[i].Name < list[j].Name
	})
	return list
}
