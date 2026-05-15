package com.xmaxxing.llm.controller;

import com.xmaxxing.llm.model.Query;
import com.xmaxxing.llm.repository.QueryRepository;
import lombok.RequiredArgsConstructor;
import lombok.Data;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;
import java.util.*;

@RestController @RequiredArgsConstructor @CrossOrigin(origins = "*")
public class LlmController {
    private final QueryRepository queryRepo;

    @Data public static class GenerateRequest { private Long user_id; private String prompt; }

    @GetMapping("/health")
    public Map<String, Object> health() { return Map.of("status", "UP", "service", "llm-service"); }

    @PostMapping("/llm/generate")
    public ResponseEntity<?> generate(@RequestBody GenerateRequest req) {
        if (req.getPrompt() == null) return ResponseEntity.badRequest().body(Map.of("error", "prompt required"));
        String response = "Mock LLM response for: " + req.getPrompt();
        Query q = new Query(); q.setUserId(req.getUser_id()); q.setPrompt(req.getPrompt()); q.setResponse(response);
        queryRepo.save(q);
        return ResponseEntity.ok(Map.of("id", q.getId(), "prompt", q.getPrompt(), "response", response));
    }

    @GetMapping("/llm/queries")
    public ResponseEntity<?> getQueries() {
        return ResponseEntity.ok(Map.of("queries", queryRepo.findTop100ByOrderByCreatedAtDesc()));
    }

    @GetMapping("/llm/queries/{id}")
    public ResponseEntity<?> getQuery(@PathVariable Long id) {
        return queryRepo.findById(id).map(ResponseEntity::ok).orElse(ResponseEntity.notFound().build());
    }
}
