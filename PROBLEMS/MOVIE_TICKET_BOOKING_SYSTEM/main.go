package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// User represents a customer
type User struct {
	ID    string
	Name  string
	Email string
}

func NewUser(id, name, email string) *User {
	return &User{
		ID:    id,
		Name:  name,
		Email: email,
	}
}

// Movie represents a film
type Movie struct {
	ID              string
	Title           string
	Description     string
	DurationMinutes int
}

func NewMovie(id, title, description string, durationMinutes int) *Movie {
	return &Movie{
		ID:              id,
		Title:           title,
		Description:     description,
		DurationMinutes: durationMinutes,
	}
}

// Theater represents a cinema hall
type Theater struct {
	ID       string
	Name     string
	Location string
	Shows    map[string]*Show
	mu       sync.RWMutex
}

func NewTheater(id, name, location string) *Theater {
	return &Theater{
		ID:       id,
		Name:     name,
		Location: location,
		Shows:    make(map[string]*Show),
	}
}

// Theater methods to manage its shows
func (t *Theater) AddShow(show *Show) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Shows[show.ID] = show
}

func (t *Theater) GetShow(showID string) *Show {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.Shows[showID]
}

func (t *Theater) GetAllShows() []*Show {
	t.mu.RLock()
	defer t.mu.RUnlock()

	shows := make([]*Show, 0, len(t.Shows))
	for _, show := range t.Shows {
		shows = append(shows, show)
	}
	return shows
}

// Seat types and statuses
type SeatType int
type SeatStatus int

const (
	SeatTypeNormal SeatType = iota
	SeatTypePremium
)

const (
	SeatStatusAvailable SeatStatus = iota
	SeatStatusBooked
)

// Seat represents a theater seat
type Seat struct {
	ID     string
	Row    int
	Column int
	Type   SeatType
	Price  float64
	status SeatStatus
	mu     sync.RWMutex
}

func NewSeat(id string, row, column int, seatType SeatType, price float64, status SeatStatus) *Seat {
	return &Seat{
		ID:     id,
		Row:    row,
		Column: column,
		Type:   seatType,
		Price:  price,
		status: status,
	}
}

func (s *Seat) GetStatus() SeatStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.status
}

func (s *Seat) SetStatus(status SeatStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = status
}

func (s *Seat) GetPrice() float64 {
	return s.Price
}

// Show represents a movie screening
type Show struct {
	ID        string
	Movie     *Movie
	StartTime time.Time
	EndTime   time.Time
	Seats     map[string]*Seat
}

func NewShow(id string, movie *Movie, startTime, endTime time.Time, seats map[string]*Seat) *Show {
	return &Show{
		ID:        id,
		Movie:     movie,
		
		StartTime: startTime,
		EndTime:   endTime,
		Seats:     seats,
	}
}

// Booking status
type BookingStatus int

const (
	BookingStatusPending BookingStatus = iota
	BookingStatusConfirmed
	BookingStatusCancelled
)

// Booking represents a ticket booking
type Booking struct {
	ID         string
	User       *User
	Show       *Show
	Seats      []*Seat
	TotalPrice float64
	Status     BookingStatus
}

func NewBooking(id string, user *User, show *Show, seats []*Seat, totalPrice float64, status BookingStatus) *Booking {
	return &Booking{
		ID:         id,
		User:       user,
		Show:       show,
		Seats:      seats,
		TotalPrice: totalPrice,
		Status:     status,
	}
}

// MovieTicketBookingSystem - main system (Singleton)
type MovieTicketBookingSystem struct {
	movies       map[string]*Movie   // ✅ Movies catalog
	theaters     map[string]*Theater // ✅ Theaters (each manages its own shows)
	bookings     map[string]*Booking // ✅ All bookings
	mu           sync.RWMutex
	bookingCount int64
}

var (
	instance *MovieTicketBookingSystem
	once     sync.Once
)

func GetBookingSystem() *MovieTicketBookingSystem {
	once.Do(func() {
		instance = &MovieTicketBookingSystem{
			movies:   make(map[string]*Movie),
			theaters: make(map[string]*Theater),
			bookings: make(map[string]*Booking),
		}
	})
	return instance
}

// Movie operations
func (bs *MovieTicketBookingSystem) AddMovie(movie *Movie) {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	bs.movies[movie.ID] = movie
}

func (bs *MovieTicketBookingSystem) GetMovie(movieID string) *Movie {
	bs.mu.RLock()
	defer bs.mu.RUnlock()
	return bs.movies[movieID]
}

func (bs *MovieTicketBookingSystem) GetAllMovies() []*Movie {
	bs.mu.RLock()
	defer bs.mu.RUnlock()

	movies := make([]*Movie, 0, len(bs.movies))
	for _, movie := range bs.movies {
		movies = append(movies, movie)
	}
	return movies
}

// Theater operations
func (bs *MovieTicketBookingSystem) AddTheater(theater *Theater) {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	bs.theaters[theater.ID] = theater
}

func (bs *MovieTicketBookingSystem) GetTheater(theaterID string) *Theater {
	bs.mu.RLock()
	defer bs.mu.RUnlock()
	return bs.theaters[theaterID]
}

func (bs *MovieTicketBookingSystem) GetAllTheaters() []*Theater {
	bs.mu.RLock()
	defer bs.mu.RUnlock()

	theaters := make([]*Theater, 0, len(bs.theaters))
	for _, theater := range bs.theaters {
		theaters = append(theaters, theater)
	}
	return theaters
}

// Booking operations
func (bs *MovieTicketBookingSystem) BookTickets(user *User, show *Show, selectedSeats []*Seat) (*Booking, error) {
	bs.mu.Lock()
	defer bs.mu.Unlock()

	// Check seat availability
	for _, seat := range selectedSeats {
		showSeat, exists := show.Seats[seat.ID]
		if !exists {
			return nil, fmt.Errorf("seat %s does not exist", seat.ID)
		}
		if showSeat.GetStatus() != SeatStatusAvailable {
			return nil, fmt.Errorf("seat %s is not available", seat.ID)
		}
	}

	// Mark seats as booked
	for _, seat := range selectedSeats {
		show.Seats[seat.ID].SetStatus(SeatStatusBooked)
	}

	// Calculate total price
	var totalPrice float64
	for _, seat := range selectedSeats {
		totalPrice += seat.GetPrice()
	}

	// Generate booking ID
	bookingID := bs.generateBookingID()

	// Create booking
	booking := NewBooking(bookingID, user, show, selectedSeats, totalPrice, BookingStatusPending)
	bs.bookings[bookingID] = booking

	return booking, nil
}

func (bs *MovieTicketBookingSystem) ConfirmBooking(bookingID string) error {
	bs.mu.Lock()
	defer bs.mu.Unlock()

	booking, exists := bs.bookings[bookingID]
	if !exists {
		return fmt.Errorf("booking not found")
	}

	if booking.Status != BookingStatusPending {
		return fmt.Errorf("booking is not in pending state")
	}

	booking.Status = BookingStatusConfirmed
	return nil
}

func (bs *MovieTicketBookingSystem) CancelBooking(bookingID string) error {
	bs.mu.Lock()
	defer bs.mu.Unlock()

	booking, exists := bs.bookings[bookingID]
	if !exists {
		return fmt.Errorf("booking not found")
	}

	if booking.Status == BookingStatusCancelled {
		return fmt.Errorf("booking is already cancelled")
	}

	booking.Status = BookingStatusCancelled

	// Release seats
	for _, seat := range booking.Seats {
		booking.Show.Seats[seat.ID].SetStatus(SeatStatusAvailable)
	}

	return nil
}

func (bs *MovieTicketBookingSystem) generateBookingID() string {
	count := atomic.AddInt64(&bs.bookingCount, 1)
	return fmt.Sprintf("BKG%s%06d", time.Now().Format("20060102150405"), count)
}

// Utility function to create seats for a show
func CreateSeats(rows, columns int) map[string]*Seat {
	seats := make(map[string]*Seat)
	for row := 1; row <= rows; row++ {
		for col := 1; col <= columns; col++ {
			seatID := fmt.Sprintf("%d-%d", row, col)
			seatType := SeatTypeNormal
			price := 100.0

			// First 2 rows are premium
			if row <= 2 {
				seatType = SeatTypePremium
				price = 150.0
			}

			seats[seatID] = NewSeat(
				seatID,
				row,
				col,
				seatType,
				price,
				SeatStatusAvailable,
			)
		}
	}
	return seats
}

func Run() {
	bookingSystem := GetBookingSystem()

	// Add movies
	movie1 := NewMovie("M1", "Avengers: Endgame", "Marvel superhero movie", 181)
	movie2 := NewMovie("M2", "Inception", "Sci-fi thriller", 148)
	movie3 := NewMovie("M3", "The Dark Knight", "Action thriller", 152)
	bookingSystem.AddMovie(movie1)
	bookingSystem.AddMovie(movie2)
	bookingSystem.AddMovie(movie3)

	// Add theaters
	theater1 := NewTheater("T1", "PVR Cinemas", "Mall Road, Delhi")
	theater2 := NewTheater("T2", "INOX", "Connaught Place, Delhi")
	bookingSystem.AddTheater(theater1)
	bookingSystem.AddTheater(theater2)

	// Add shows to theaters (✅ FIXED: Shows added to theaters, not booking system)
	now := time.Now()
	show1 := NewShow(
		"S1",
		movie1,
		now.Add(2*time.Hour),
		now.Add(2*time.Hour).Add(time.Duration(movie1.DurationMinutes)*time.Minute),
		CreateSeats(10, 10),
	)
	
	show2 := NewShow(
		"S2",
		movie2,
		now.Add(5*time.Hour),
		now.Add(5*time.Hour).Add(time.Duration(movie2.DurationMinutes)*time.Minute),
		CreateSeats(8, 10),
	)
	show3 := NewShow(
		"S3",
		movie3,
		now.Add(3*time.Hour),
		now.Add(3*time.Hour).Add(time.Duration(movie3.DurationMinutes)*time.Minute),
		CreateSeats(12, 12),
	)

	theater1.AddShow(show1)
	theater1.AddShow(show2)
	theater2.AddShow(show3)

	// Create users
	user1 := NewUser("U1", "John Doe", "john@example.com")
	user2 := NewUser("U2", "Jane Smith", "jane@example.com")

	fmt.Println("=== Movie Ticket Booking System Demo ===\n")

	// Display available movies
	fmt.Println("Available Movies:")
	for _, movie := range bookingSystem.GetAllMovies() {
		fmt.Printf("- %s: %s (%d mins)\n", movie.ID, movie.Title, movie.DurationMinutes)
	}
	fmt.Println()

	// Display available theaters and their shows
	fmt.Println("Available Theaters and Shows:")
	for _, theater := range bookingSystem.GetAllTheaters() {
		fmt.Printf("- %s: %s at %s\n", theater.ID, theater.Name, theater.Location)
		for _, show := range theater.GetAllShows() {
			fmt.Printf("  * Show %s: %s at %s\n", show.ID, show.Movie.Title, show.StartTime.Format("15:04"))
		}
	}
	fmt.Println()

	// User 1: Book premium seats for show 1
	fmt.Println("User 1 booking premium seats for Avengers...")
	selectedSeats1 := []*Seat{
		show1.Seats["1-5"],
		show1.Seats["1-6"],
	}

	booking1, err := bookingSystem.BookTickets(user1, show1, selectedSeats1)
	if err != nil {
		fmt.Printf("Booking failed: %v\n", err)
		return
	}
	fmt.Printf("✓ Booking successful! ID: %s, Total: ₹%.2f\n", booking1.ID, booking1.TotalPrice)

	// Confirm booking
	if err := bookingSystem.ConfirmBooking(booking1.ID); err != nil {
		fmt.Printf("Failed to confirm booking: %v\n", err)
		return
	}
	fmt.Printf("✓ Booking confirmed: %s\n\n", booking1.ID)

	// User 2: Book normal seats for show 2
	fmt.Println("User 2 booking normal seats for Inception...")
	selectedSeats2 := []*Seat{
		show2.Seats["5-5"],
		show2.Seats["5-6"],
		show2.Seats["5-7"],
	}

	booking2, err := bookingSystem.BookTickets(user2, show2, selectedSeats2)
	if err != nil {
		fmt.Printf("Booking failed: %v\n", err)
		return
	}
	fmt.Printf("✓ Booking successful! ID: %s, Total: ₹%.2f\n", booking2.ID, booking2.TotalPrice)
	fmt.Println()

	// Try to book already booked seat (should fail)
	fmt.Println("User 2 trying to book already booked seat...")
	conflictSeats := []*Seat{
		show1.Seats["1-5"], // Already booked by User 1
	}

	_, err = bookingSystem.BookTickets(user2, show1, conflictSeats)
	if err != nil {
		fmt.Printf("✗ Booking failed as expected: %v\n\n", err)
	}

	// Cancel booking2
	fmt.Println("User 2 cancelling their booking...")
	if err := bookingSystem.CancelBooking(booking2.ID); err != nil {
		fmt.Printf("Failed to cancel booking: %v\n", err)
		return
	}
	fmt.Printf("✓ Booking cancelled: %s\n", booking2.ID)
	fmt.Printf("✓ Seats released and available again\n\n")

	// Summary
	fmt.Println("=== Booking Summary ===")
	fmt.Printf("Total bookings made: %d\n", len(bookingSystem.bookings))

	for _, booking := range bookingSystem.bookings {
		status := "Pending"
		if booking.Status == BookingStatusConfirmed {
			status = "Confirmed"
		} else if booking.Status == BookingStatusCancelled {
			status = "Cancelled"
		}
		fmt.Printf("- %s: User %s, Show %s , %d seats, ₹%.2f [%s]\n",
			booking.ID,
			booking.User.Name,
			booking.Show.Movie.Title,
			len(booking.Seats),
			booking.TotalPrice,
			status,
		)
	}
}

func main() {
	Run()
}
