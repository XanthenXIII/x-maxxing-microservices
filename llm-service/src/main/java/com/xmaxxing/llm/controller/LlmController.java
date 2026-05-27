package com.xmaxxing.llm.controller;

import com.xmaxxing.llm.model.Query;
import com.xmaxxing.llm.repository.QueryRepository;
import lombok.RequiredArgsConstructor;
import lombok.Data;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;
import org.springframework.web.client.RestClient;
import org.springframework.web.client.RestClientException;

import java.time.Duration;
import java.util.*;

@RestController
@RequiredArgsConstructor
@CrossOrigin(origins = "*")
public class LlmController {
    private final QueryRepository queryRepo;

    @Value("${ollama.url:http://ollama:11434}")
    private String ollamaUrl;

    @Value("${ollama.model:llama3.2}")
    private String ollamaModel;

    private RestClient client;

    private RestClient http() {
        if (client == null) {
            client = RestClient.builder().baseUrl(ollamaUrl).build();
        }
        return client;
    }

    @Data
    public static class GenerateRequest {
        private Long user_id;
        private String prompt;
        private String model; // optional override
    }

    @Data
    public static class OllamaRequest {
        private String model;
        private String prompt;
        private boolean stream = false;
    }

    @Data
    public static class OllamaResponse {
        private String model;
        private String response;
        private Boolean done;
        private String error;
    }

    @GetMapping("/health")
    public Map<String, Object> health() {
        return Map.of("status", "UP", "service", "llm-service", "ollamaUrl", ollamaUrl, "model", ollamaModel);
    }

    @PostMapping("/llm/generate")
    public ResponseEntity<?> generate(@RequestBody GenerateRequest req) {
        if (req.getPrompt() == null || req.getPrompt().isBlank()) {
            return ResponseEntity.badRequest().body(Map.of("error", "prompt required"));
        }

        String modelToUse = (req.getModel() != null && !req.getModel().isBlank()) ? req.getModel() : ollamaModel;

        OllamaRequest payload = new OllamaRequest();
        payload.setModel(modelToUse);
        payload.setPrompt(req.getPrompt());
        payload.setStream(false);

        String responseText;
        try {
            OllamaResponse ollama = http()
                    .post()
                    .uri("/api/generate")
                    .body(payload)
                    .retrieve()
                    .body(OllamaResponse.class);

            if (ollama == null || ollama.getResponse() == null) {
                return ResponseEntity.status(502).body(Map.of(
                        "error", "Empty response from Ollama",
                        "ollamaUrl", ollamaUrl,
                        "model", modelToUse
                ));
            }
            responseText = ollama.getResponse();
        } catch (RestClientException e) {
            return ResponseEntity.status(502).body(Map.of(
                    "error", "Failed to reach Ollama: " + e.getMessage(),
                    "ollamaUrl", ollamaUrl,
                    "model", modelToUse,
                    "hint", "Make sure Ollama is running (ollama serve) and the model is pulled (ollama pull " + modelToUse + ")"
            ));
        }

        Query q = new Query();
        q.setUserId(req.getUser_id());
        q.setPrompt(req.getPrompt());
        q.setResponse(responseText);
        queryRepo.save(q);

        return ResponseEntity.ok(Map.of(
                "id", q.getId(),
                "prompt", q.getPrompt(),
                "response", responseText,
                "model", modelToUse
        ));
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
