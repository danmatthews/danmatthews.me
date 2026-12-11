package site

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"syscall"
	"time"
	"unicode/utf8"

	"go.laravel.com/config"
	"go.laravel.com/cookie"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
	_ "golang.org/x/image/webp"
)

type Photo struct {
	ID      string  `json:"id"`
	File    string  `json:"file"`
	Width   int     `json:"width"`
	Height  int     `json:"height"`
	Caption string  `json:"caption"`
	Date    *string `json:"date"`
	URL     string  `json:"url,omitempty"`
	Src     string  `json:"src,omitempty"`
}
type PhotoStore struct{ Root string }

var photoPath = regexp.MustCompile(`^minipainting/[a-z0-9]+\.(jpe?g|png|webp)$`)

func (s *PhotoStore) All() ([]Photo, error) {
	photos := []Photo{}
	b, err := os.ReadFile(filepath.Join(s.Root, "minipainting.json"))
	if errors.Is(err, os.ErrNotExist) {
		return photos, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(b, &photos); err != nil {
		return nil, err
	}
	for _, p := range photos {
		if !photoPath.MatchString(p.File) {
			return nil, fmt.Errorf("unsafe photo path %q", p.File)
		}
	}
	if photos == nil {
		photos = []Photo{}
	}
	return photos, nil
}
func atomicWrite(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".pending-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// flock also serializes CLI imports against requests and other server processes.
func (s *PhotoStore) change(fn func([]Photo) ([]Photo, error)) error {
	if err := os.MkdirAll(s.Root, 0755); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(s.Root, ".photos.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	photos, err := s.All()
	if err != nil {
		return err
	}
	photos, err = fn(photos)
	if err != nil {
		return err
	}
	if photos == nil {
		photos = []Photo{}
	}
	data, err := json.MarshalIndent(photos, "", "    ")
	if err != nil {
		return err
	}
	return atomicWrite(filepath.Join(s.Root, "minipainting.json"), data)
}
func dateValue(p Photo) string {
	if p.Date == nil {
		return ""
	}
	return *p.Date
}
func insertPhoto(photos []Photo, p Photo) []Photo {
	at := 0
	for i, other := range photos {
		if dateValue(other) > dateValue(p) {
			at = i + 1
		}
	}
	photos = append(photos, Photo{})
	copy(photos[at+1:], photos[at:])
	photos[at] = p
	return photos
}
func photoProps(r *web.Request) ([]Photo, error) {
	photos, err := From(r).Photos.All()
	for i := range photos {
		photos[i].Src = baseURL(r) + "/storage/" + photos[i].File
	}
	return photos, err
}
func gallery(r *web.Request) *web.Response {
	photos, err := photoProps(r)
	if err != nil {
		return web.Fail(err)
	}
	page := r.Page(15)
	start := min(len(photos), page.Offset())
	end := start + min(15, len(photos)-start)
	var next any
	if end < len(photos) {
		next = page.Number + 1
	}
	return inertia.Render("Gallery/Index", inertia.Props{"intro": From(r).Content.Gallery, "photos": inertia.Merge(photos[start:end]), "total": len(photos), "nextPage": next})
}
func galleryJSON(r *web.Request) *web.Response {
	photos, err := From(r).Photos.All()
	if err != nil {
		return web.Fail(err)
	}
	for i := range photos {
		photos[i].URL = baseURL(r) + "/storage/" + photos[i].File
	}
	return web.JSON(map[string]any{"photos": photos})
}
func photoFile(r *web.Request) *web.Response {
	path := "minipainting/" + r.PathValue("file")
	if !photoPath.MatchString(path) {
		return web.Abort(404)
	}
	return web.File(filepath.Join(From(r).Photos.Root, "public", path))
}

func rememberToken(r *web.Request) string {
	password := From(r).Password
	if password == "" {
		return ""
	}
	h := hmac.New(sha256.New, []byte(config.From(r).App.Key))
	h.Write([]byte(password))
	return hex.EncodeToString(h.Sum(nil))
}
func unlocked(r *web.Request) bool {
	token := rememberToken(r)
	if token == "" {
		return false
	}
	stored, _ := r.Session().Value[string]("manage.token")
	return hmac.Equal([]byte(token), []byte(stored)) || hmac.Equal([]byte(token), []byte(r.CookieValue("manage_go_remember")))
}

type manageAuth struct{}

func (manageAuth) Handle(r *web.Request, next web.Next) *web.Response {
	if !unlocked(r) {
		if r.Method == "GET" {
			r.Session().Put("manage.intended", r.URL.RequestURI())
		}
		return web.Redirect("/manage/login")
	}
	r.Session().Put("manage.token", rememberToken(r))
	return next(r)
}
func login(r *web.Request) *web.Response {
	if unlocked(r) {
		return web.Redirect("/manage")
	}
	return inertia.Render("Manage/Login")
}
func unlock(r *web.Request) *web.Response {
	input, err := r.Bind[struct {
		Password string `json:"password"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if From(r).Password == "" || subtle.ConstantTimeCompare([]byte(input.Password), []byte(From(r).Password)) != 1 {
		return web.Redirect("/manage/login").WithError("password", "That password isn't right.")
	}
	r.Session().Regenerate()
	r.Session().Put("manage.token", rememberToken(r))
	intended, _ := r.Session().Pull[string]("manage.intended")
	if intended == "" {
		intended = "/manage"
	}
	return web.Redirect(intended).WithCookie(cookie.New("manage_go_remember", rememberToken(r), 90*24*time.Hour))
}
func lock(r *web.Request) *web.Response {
	r.Session().Invalidate()
	return web.Redirect("/manage/login").WithoutCookie("manage_go_remember")
}
func dashboard(r *web.Request) *web.Response {
	photos, err := From(r).Photos.All()
	if err != nil {
		return web.Fail(err)
	}
	summary := fmt.Sprintf("%d photos", len(photos))
	if len(photos) == 1 {
		summary = "1 photo"
	}
	return inertia.Render("Manage/Index", inertia.Props{"sections": []map[string]string{{"title": "Miniature painting", "description": "Upload, caption and reorder gallery photos.", "summary": summary, "url": baseURL(r) + "/manage/minipainting"}}})
}
func managePhotos(r *web.Request) *web.Response {
	photos, err := photoProps(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Manage/MiniPainting", inertia.Props{"photos": photos})
}

type photoInput struct {
	Caption string      `json:"caption"`
	Date    string      `json:"date"`
	Image   *web.Upload `json:"image"`
}

func validPhotoInput(in photoInput) *web.Response {
	if utf8.RuneCountInString(in.Caption) > 500 {
		return web.Back().WithError("caption", "The caption must not exceed 500 characters.")
	}
	if in.Date != "" {
		if _, err := time.Parse("2006-01-02", in.Date); err != nil {
			return web.Back().WithError("date", "Use a date in Y-m-d format.")
		}
	}
	return nil
}
func storePhoto(r *web.Request) *web.Response {
	in, err := r.Bind[photoInput]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := validPhotoInput(in); invalid != nil {
		return invalid
	}
	if in.Image == nil || in.Image.Size > 10*1024*1024 {
		return web.Back().WithError("image", "Choose a JPEG, PNG or WebP image no larger than 10 MB.")
	}
	file, err := in.Image.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	size, format, err := image.DecodeConfig(file)
	if err != nil || (format != "jpeg" && format != "png" && format != "webp") || size.Width <= 0 || size.Height <= 0 || int64(size.Width)*int64(size.Height) > 100_000_000 {
		return web.Back().WithError("image", "Choose a valid JPEG, PNG or WebP image.")
	}
	id := make([]byte, 16)
	if _, err = rand.Read(id); err != nil {
		return web.Fail(err)
	}
	if in.Date == "" {
		in.Date = time.Now().Format("2006-01-02")
	}
	p := Photo{ID: hex.EncodeToString(id), Width: size.Width, Height: size.Height, Caption: in.Caption, Date: &in.Date}
	p.File = "minipainting/" + p.ID + "." + format
	data, err := os.ReadFile(in.Image.Path())
	if err != nil {
		return web.Fail(err)
	}
	store := From(r).Photos
	err = store.change(func(photos []Photo) ([]Photo, error) {
		if err := atomicWrite(filepath.Join(store.Root, "public", p.File), data); err != nil {
			return nil, err
		}
		return insertPhoto(photos, p), nil
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
func updatePhoto(r *web.Request) *web.Response {
	in, err := r.Bind[photoInput]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := validPhotoInput(in); invalid != nil {
		return invalid
	}
	err = From(r).Photos.change(func(photos []Photo) ([]Photo, error) {
		for i, p := range photos {
			if p.ID == r.PathValue("id") {
				old := dateValue(p)
				p.Caption = in.Caption
				p.Date = nil
				if in.Date != "" {
					p.Date = &in.Date
				}
				if old == in.Date {
					photos[i] = p
					return photos, nil
				}
				return insertPhoto(append(photos[:i], photos[i+1:]...), p), nil
			}
		}
		return photos, nil
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
func orderPhotos(r *web.Request) *web.Response {
	in, err := r.Bind[struct {
		IDs []string `json:"ids"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if in.IDs == nil {
		return web.Back().WithError("ids", "Supply the photo IDs in order.")
	}
	positions := map[string]int{}
	for i, id := range in.IDs {
		positions[id] = i
	}
	position := func(id string) int {
		if p, ok := positions[id]; ok {
			return p
		}
		return len(in.IDs)
	}
	err = From(r).Photos.change(func(photos []Photo) ([]Photo, error) {
		sort.SliceStable(photos, func(i, j int) bool { return position(photos[i].ID) < position(photos[j].ID) })
		return photos, nil
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
func deletePhoto(r *web.Request) *web.Response {
	store := From(r).Photos
	var removed string
	err := store.change(func(photos []Photo) ([]Photo, error) {
		for i, p := range photos {
			if p.ID == r.PathValue("id") {
				removed = p.File
				return append(photos[:i], photos[i+1:]...), nil
			}
		}
		return photos, nil
	})
	if err == nil && removed != "" {
		err = os.Remove(filepath.Join(store.Root, "public", removed))
		if errors.Is(err, os.ErrNotExist) {
			err = nil
		}
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
