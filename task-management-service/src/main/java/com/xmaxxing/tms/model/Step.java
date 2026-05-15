package com.xmaxxing.tms.model;

import jakarta.persistence.*;
import lombok.Data;
import java.time.LocalDateTime;

@Entity @Table(name = "steps") @Data
public class Step {
    @Id @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Long id;
    @Column(name = "goal_id", nullable = false)
    private Long goalId;
    @Column(nullable = false)
    private String title;
    private String description;
    @Column(name = "is_completed")
    private Boolean isCompleted = false;
    @Column(name = "created_at")
    private LocalDateTime createdAt = LocalDateTime.now();
}
