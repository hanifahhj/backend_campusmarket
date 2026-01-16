package com.example.userservice.controller;

import com.example.userservice.model.User;
import com.example.userservice.service.UserService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.ResponseEntity; // <--- SAYA TAMBAHKAN INI
import org.springframework.web.bind.annotation.*;

import java.util.List;
import java.util.Optional;

@RestController
// @RequestMapping("/users") <--- SAYA HAPUS INI AGAR URL REGISTER SESUAI FLUTTER
@CrossOrigin(origins = "*")  // <--- WAJIB ADA AGAR CHROME TIDAK ERROR (CORS)
public class UserController {

    @Autowired
    private UserService userService;

    // ====================================================
    // 1. AUTHENTICATION (Sesuai request Flutter kamu)
    // ====================================================

    // URL: http://localhost:8091/register
    @PostMapping("/register")
    public User register(@RequestBody User user) {
        return userService.register(user);
    }

    // URL: http://localhost:8091/login
    @PostMapping("/login")
    public Optional<User> login(@RequestBody User user) {
        return userService.login(user.getEmail(), user.getPassword());
    }

    // ====================================================
    // 2. CRUD USER LAINNYA
    // ====================================================

    // URL: http://localhost:8091/users  (Get All)
    @GetMapping("/users")
    public List<User> getAllUsers() {
        return userService.getAllUsers();
    }

    // URL: http://localhost:8091/users/{id} (Get One)
    // 🔥 BAGIAN INI SAYA PERBAIKI AGAR RESPON LEBIH RAPI KE FLUTTER
    @GetMapping("/users/{id}")
    public ResponseEntity<User> getUser(@PathVariable Long id) {
        Optional<User> user = userService.getUser(id);
        
        // Jika User Ditemukan -> Kirim data + Status 200 OK
        // Jika Tidak Ditemukan -> Kirim Status 404 Not Found
        return user.map(ResponseEntity::ok)
                   .orElseGet(() -> ResponseEntity.notFound().build());
    }

    // URL: http://localhost:8091/users/{id} (Update)
    @PutMapping("/users/{id}")
    public User updateUser(@PathVariable Long id, @RequestBody User user) {
        return userService.updateUser(id, user);
    }

    // URL: http://localhost:8091/users/{id} (Delete)
    @DeleteMapping("/users/{id}")
    public String deleteUser(@PathVariable Long id) {
        userService.deleteUser(id);
        return "User deleted";
    }
}