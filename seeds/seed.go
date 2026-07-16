package seeds

import (
	"send_email_go_rest/models"
)

// Seed adalah data orang yang sebelumnya berasal dari people.json,
// sekarang di-hardcode langsung sebagai kode Go.
var Seed = []models.Person{
	{ID: 1, Nama: "Bewildered Toad2018", Email: "bewildered.toad2018@maildrop.cc", Password: "84271563", Title: "Software Engineer"},
	{ID: 2, Nama: "Lukas Enembe", Email: "lukas.enembe@maildrop.cc", Password: "13875264", Title: "Product Manager"},
	{ID: 3, Nama: "Ganesha Angular", Email: "ganesha.angular@maildrop.cc", Password: "56218473", Title: "Frontend Developer"},
	{ID: 4, Nama: "Rawanda Gustavo", Email: "rawanda.gustavo@maildrop.cc", Password: "71463852", Title: "Data Analyst"},
	{ID: 5, Nama: "Justin Trudeo", Email: "justin.trudeo@maildrop.cc", Password: "28564713", Title: "HR Manager"},
	{ID: 6, Nama: "Joni Laksono", Email: "joni.laksono@maildrop.cc", Password: "63821475", Title: "Marketing Specialist"},
	{ID: 7, Nama: "Kunto Afandi", Email: "kunto.afandi@maildrop.cc", Password: "45178263", Title: "Sales Executive"},
	{ID: 8, Nama: "Jennifer Aston", Email: "jennifer.aston@maildrop.cc", Password: "82736154", Title: "UI/UX Designer"},
	{ID: 9, Nama: "Peter Sondakh", Email: "peter.sondakh@maildrop.cc", Password: "17452683", Title: "DevOps Engineer"},
	{ID: 10, Nama: "Nosferatu Gigi", Email: "nosferatu.gigi@maildrop.cc", Password: "53867214", Title: "QA Engineer"},
	{ID: 11, Nama: "Fakhrul Arshad", Email: "fakhrul.arshad@maildrop.cc", Password: "24681357", Title: "Finance Manager"},
	{ID: 12, Nama: "Brewin Toraja", Email: "brewin.toraja@maildrop.cc", Password: "68213547", Title: "Business Analyst"},
	{ID: 13, Nama: "Santoso Aji", Email: "santoso.aji@maildrop.cc", Password: "31572846", Title: "Customer Support Lead"},
	{ID: 14, Nama: "Susno Triaji", Email: "susno.triaji@maildrop.cc", Password: "47825163", Title: "Content Writer"},
	{ID: 15, Nama: "Katerina Dovan", Email: "katerina.dovan@maildrop.cc", Password: "15734286", Title: "Project Manager"},
	{ID: 16, Nama: "Cecilia Memey", Email: "cecilia.memey@maildrop.cc", Password: "82461735", Title: "System Administrator"},
	{ID: 17, Nama: "Fandi Akbar", Email: "fandi.akbar@maildrop.cc", Password: "36158427", Title: "Graphic Designer"},
	{ID: 18, Nama: "Jonathan Joestar", Email: "jonathan.joestar@maildrop.cc", Password: "74213865", Title: "Legal Counsel"},
	{ID: 19, Nama: "Costelo Damara", Email: "costelo.damara@maildrop.cc", Password: "61385274", Title: "Operations Manager"},
	{ID: 20, Nama: "Jacinto Hector", Email: "jacinto.hector@maildrop.cc", Password: "28647153", Title: "Account Executive"},
}

// GetPeople mengembalikan seed data orang.
func GetPeople() []models.Person {
	return Seed
}
