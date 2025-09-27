package services

import (
    "fmt"
    "mahasiswa-app/models"
)

var DataMahasiswa []models.Mahasiswa

// TambahMahasiswa menambahkan mahasiswa baru
func TambahMahasiswa(m models.Mahasiswa) {
    DataMahasiswa = append(DataMahasiswa, m)
    fmt.Println("✅ Mahasiswa berhasil ditambahkan!")
}

// TampilMahasiswa menampilkan semua data mahasiswa
func TampilMahasiswa() {
    if len(DataMahasiswa) == 0 {
        fmt.Println("⚠️ Belum ada data mahasiswa.")
        return
    }

    fmt.Println("\n📋 Daftar Mahasiswa:")
    for i, m := range DataMahasiswa {
        fmt.Printf("%d. %s (%s), Umur: %d, Jurusan: %s\n", i+1, m.Nama, m.NIM, m.Umur, m.Jurusan)
    }
}

// HapusMahasiswa menghapus mahasiswa berdasarkan index
func HapusMahasiswa(index int) {
    if index < 0 || index >= len(DataMahasiswa) {
        fmt.Println("❌ Index tidak valid!")
        return
    }

    DataMahasiswa = append(DataMahasiswa[:index], DataMahasiswa[index+1:]...)
    fmt.Println("🗑️ Mahasiswa berhasil dihapus!")
}
