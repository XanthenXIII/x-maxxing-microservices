package com.xmaxxing.tms.controller;

import com.xmaxxing.tms.model.Step;
import com.xmaxxing.tms.repository.StepRepository;
import lombok.RequiredArgsConstructor;
import lombok.Data;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;
import java.util.*;

@RestController @RequiredArgsConstructor @CrossOrigin(origins = "*")
public class StepController {
    private final StepRepository stepRepo;

    @Data public static class CreateStepRequest { private Long goal_id; private String title; private String description; private Boolean is_completed; }

    @PostMapping("/subgoals")
    public ResponseEntity<?> create(@RequestBody CreateStepRequest req) {
        Step s = new Step(); s.setGoalId(req.getGoal_id()); s.setTitle(req.getTitle()); s.setDescription(req.getDescription());
        return ResponseEntity.ok(Map.of("id", stepRepo.save(s).getId(), "message", "Subgoal created"));
    }

    @GetMapping("/subgoals/{goalId}")
    public List<Step> getByGoal(@PathVariable Long goalId) { return stepRepo.findByGoalId(goalId); }

    @PutMapping("/subgoals/{id}")
    public ResponseEntity<?> update(@PathVariable Long id, @RequestBody CreateStepRequest req) {
        return stepRepo.findById(id).map(s -> {
            if (req.getTitle() != null) s.setTitle(req.getTitle());
            if (req.getDescription() != null) s.setDescription(req.getDescription());
            if (req.getIs_completed() != null) s.setIsCompleted(req.getIs_completed());
            stepRepo.save(s);
            return ResponseEntity.ok(Map.of("message", "Updated"));
        }).orElse(ResponseEntity.notFound().build());
    }

    @DeleteMapping("/subgoals/{id}")
    public ResponseEntity<?> delete(@PathVariable Long id) {
        if (!stepRepo.existsById(id)) return ResponseEntity.notFound().build();
        stepRepo.deleteById(id);
        return ResponseEntity.ok(Map.of("message", "Deleted"));
    }
}
