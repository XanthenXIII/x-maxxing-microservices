package com.xmaxxing.tms.controller;

import com.xmaxxing.tms.model.Goal;
import com.xmaxxing.tms.repository.GoalRepository;
import com.xmaxxing.tms.repository.StepRepository;
import lombok.RequiredArgsConstructor;
import lombok.Data;
import org.springframework.http.ResponseEntity;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.web.bind.annotation.*;
import java.util.*;

@RestController @RequiredArgsConstructor @CrossOrigin(origins = "*")
public class GoalController {
    private final GoalRepository goalRepo;
    private final StepRepository stepRepo;

    @Data public static class CreateGoalRequest { private Long user_id; private String title; private String description; }

    @GetMapping("/health")
    public Map<String, Object> health() { return Map.of("status", "UP", "service", "task-management-service"); }

    @PostMapping("/goals")
    public ResponseEntity<?> create(@RequestBody CreateGoalRequest req) {
        Goal g = new Goal(); g.setUserId(req.getUser_id()); g.setTitle(req.getTitle()); g.setDescription(req.getDescription());
        return ResponseEntity.ok(Map.of("id", goalRepo.save(g).getId(), "message", "Goal created"));
    }

    @GetMapping("/goals/{userId}")
    public List<Goal> getByUser(@PathVariable Long userId) { return goalRepo.findByUserId(userId); }

    @GetMapping("/goalsbyId/{id}")
    public ResponseEntity<?> getById(@PathVariable Long id) {
        return goalRepo.findById(id).map(ResponseEntity::ok).orElse(ResponseEntity.notFound().build());
    }

    @PutMapping("/goals/{id}")
    public ResponseEntity<?> update(@PathVariable Long id, @RequestBody CreateGoalRequest req) {
        return goalRepo.findById(id).map(g -> {
            if (req.getTitle() != null) g.setTitle(req.getTitle());
            if (req.getDescription() != null) g.setDescription(req.getDescription());
            goalRepo.save(g);
            return ResponseEntity.ok(Map.of("message", "Updated"));
        }).orElse(ResponseEntity.notFound().build());
    }

    @DeleteMapping("/goals/{id}") @Transactional
    public ResponseEntity<?> delete(@PathVariable Long id) {
        if (!goalRepo.existsById(id)) return ResponseEntity.notFound().build();
        stepRepo.deleteByGoalId(id); goalRepo.deleteById(id);
        return ResponseEntity.ok(Map.of("message", "Deleted"));
    }
}
