package bookstore

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
)

type Server struct {
	logger zerolog.Logger
	svc    *BookService
}

func NewServer(l zerolog.Logger, svc *BookService) *Server {
	return &Server{
		logger: l,
		svc:    svc,
	}
}

func (s *Server) InitServer() {
	r := mux.NewRouter()
	s.RegisterRoutes(r)
	s.logger.Info().Msg("init server")
	http.Handle("/", r)
	log.Fatal(http.ListenAndServe("localhost:9010", r))
}

func (s *Server) RegisterRoutes(router *mux.Router) func(router *mux.Router) {
	return func(router *mux.Router) {
		router.HandleFunc("/books", s.CreateBook).Methods("POST")
		router.HandleFunc("/books", s.GetBooks).Methods("GET")
		//router.HandleFunc("/books/{id}", s.svc.GetBookByID).Methods("GET")
		//router.HandleFunc("/books/{id}", s.svc.UpdateBook).Methods("PUT")
		//router.HandleFunc("/books/{id}", s.svc.DeleteBook).Methods("DELETE")
	}
}

func (s *Server) GetBooks(w http.ResponseWriter, r *http.Request) {

	books, err := s.svc.GetBooks()
	if err != nil {
		s.logger.Err(err).Msg("failed to read while creating books")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("server unavailable"))
		return
	}
	out, err := json.Marshal(books)
	if err != nil {
		s.logger.Err(err).Msg("failed to read while creating books")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("server unavailable"))
		return
	}
	w.WriteHeader(http.StatusCreated)
	w.Write(out)
}
func (s *Server) CreateBook(w http.ResponseWriter, r *http.Request) {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		s.logger.Err(err).Msg("failed to read while creating books")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("unknown"))
		return
	}
	book := &Book{}
	json.Unmarshal(bodyBytes, book)
	if err != nil {
		s.logger.Err(err).Msg("failed to read while creating books")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("wrong data format"))
		return
	}

	if err := s.svc.CreateBooks(book); err != nil {
		s.logger.Err(err).Msg("failed to read while creating books")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("server unavailable"))
		return
	}
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`OK`))
}
func (s *Server) GetBooById() {}
func (s *Server) UpdateBook() {}
func (s *Server) DelteBook()  {}

func WriteSuccess() {

}

func WriteFailure() {}
