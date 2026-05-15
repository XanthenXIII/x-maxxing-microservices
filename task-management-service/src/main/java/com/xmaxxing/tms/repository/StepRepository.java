package com.xmaxxing.tms.repository;

import com.xmaxxing.tms.model.Step;
import org.springframework.data.jpa.repository.JpaRepository;
import java.util.List;

public interface StepRepository extends JpaRepository<Step, Long> {
    List<Step> findByGoalId(Long goalId);
    void deleteByGoalId(Long goalId);
}
