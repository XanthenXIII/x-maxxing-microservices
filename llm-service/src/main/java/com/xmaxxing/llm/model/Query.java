package com.xmaxxing.llm.model;

import jakarta.persistence.*;
import lombok.Data;
import java.time.LocalDateTime;

@Entity @Table(name = "queries") @Data
public class Query {
    @Id @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Long id;
    @Column(name = "user_id")
    private Long userId;
    @Column(nullable = false, columnDefinition = "TEXT")
    private String prompt;
    @Column(columnDefinition = "TEXT")
    private String response;
    @Column(name = "created_at")
    private LocalDateTime createdAt = LocalDateTime.now();
}
