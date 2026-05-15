package com.xmaxxing.llm.repository;

import com.xmaxxing.llm.model.Query;
import org.springframework.data.jpa.repository.JpaRepository;
import java.util.List;

public interface QueryRepository extends JpaRepository<Query, Long> {
    List<Query> findTop100ByOrderByCreatedAtDesc();
}
