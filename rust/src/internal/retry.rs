use std::time::Duration;

pub(crate) fn delay(initial_wait: Duration, max_wait: Duration, failed_attempt: usize) -> Duration {
    let multiplier = 2_u32.saturating_pow(failed_attempt.saturating_sub(1) as u32);
    initial_wait.saturating_mul(multiplier).min(max_wait)
}

#[cfg(test)]
mod tests {
    use super::delay;
    use std::time::Duration;

    #[test]
    fn exponential_delay_is_capped() {
        assert_eq!(
            delay(Duration::from_secs(5), Duration::from_secs(30), 1),
            Duration::from_secs(5)
        );
        assert_eq!(
            delay(Duration::from_secs(5), Duration::from_secs(30), 3),
            Duration::from_secs(20)
        );
        assert_eq!(
            delay(Duration::from_secs(5), Duration::from_secs(30), 4),
            Duration::from_secs(30)
        );
    }
}
