package seeds

import (
	"send_email_go_rest/models"
)

// Seed adalah data orang yang sebelumnya berasal dari people.json,
// sekarang di-hardcode langsung sebagai kode Go.
var Seed = []models.User{
	{Name: "Bewildered Toad2018", Email: "bewildered.toad2018@maildrop.cc", Password: "84271563", Title: "Software Engineer"},
	{Name: "Lukas Enembe", Email: "lukas.enembe@maildrop.cc", Password: "13875264", Title: "Product Manager"},
	{Name: "Ganesha Angular", Email: "ganesha.angular@maildrop.cc", Password: "56218473", Title: "Frontend Developer"},
	{Name: "Rawanda Gustavo", Email: "rawanda.gustavo@maildrop.cc", Password: "71463852", Title: "Data Analyst"},
	{Name: "Justin Trudeo", Email: "justin.trudeo@maildrop.cc", Password: "28564713", Title: "HR Manager"},
	{Name: "Joni Laksono", Email: "joni.laksono@maildrop.cc", Password: "63821475", Title: "Marketing Specialist"},
	{Name: "Kunto Afandi", Email: "kunto.afandi@maildrop.cc", Password: "45178263", Title: "Sales Executive"},
	{Name: "Jennifer Aston", Email: "jennifer.aston@maildrop.cc", Password: "82736154", Title: "UI/UX Designer"},
	{Name: "Peter Sondakh", Email: "peter.sondakh@maildrop.cc", Password: "17452683", Title: "DevOps Engineer"},
	{Name: "Nosferatu Gigi", Email: "nosferatu.gigi@maildrop.cc", Password: "53867214", Title: "QA Engineer"},
	{Name: "Fakhrul Arshad", Email: "fakhrul.arshad@maildrop.cc", Password: "24681357", Title: "Finance Manager"},
	{Name: "Brewin Toraja", Email: "brewin.toraja@maildrop.cc", Password: "68213547", Title: "Business Analyst"},
	{Name: "Santoso Aji", Email: "santoso.aji@maildrop.cc", Password: "31572846", Title: "Customer Support Lead"},
	{Name: "Susno Triaji", Email: "susno.triaji@maildrop.cc", Password: "47825163", Title: "Content Writer"},
	{Name: "Katerina Dovan", Email: "katerina.dovan@maildrop.cc", Password: "15734286", Title: "Project Manager"},
	{Name: "Cecilia Memey", Email: "cecilia.memey@maildrop.cc", Password: "82461735", Title: "System Administrator"},
	{Name: "Fandi Akbar", Email: "fandi.akbar@maildrop.cc", Password: "36158427", Title: "Graphic Designer"},
	{Name: "Jonathan Joestar", Email: "jonathan.joestar@maildrop.cc", Password: "74213865", Title: "Legal Counsel"},
	{Name: "Costelo Damara", Email: "costelo.damara@maildrop.cc", Password: "61385274", Title: "Operations Manager"},
	{Name: "Jacinto Hector", Email: "jacinto.hector@maildrop.cc", Password: "28647153", Title: "Account Executive"},
}

// GetPeople mengembalikan seed data orang.
func GetPeople() []models.User {
	return Seed
}
