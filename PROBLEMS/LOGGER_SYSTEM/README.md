Requirements

    The logging framework should support different log levels, such as DEBUG, INFO, WARNING, ERROR, and FATAL.
    It should allow logging messages with a timestamp, log level, and message content.
    The framework should support multiple output destinations, such as console, file, and database.
    It should provide a configuration mechanism to set the log level and output destination.
    The logging framework should be thread-safe to handle concurrent logging from multiple threads.
    It should be extensible to accommodate new log levels and output destinations in the future.


Classes, Interfaces and Enumerations

    The LogLevel enum defines the different log levels supported by the logging framework.
    The LogMessage class represents a log message with a timestamp, log level, and message content.
    The LogAppender interface defines the contract for appending log messages to different output destinations.
    The ConsoleAppender, FileAppender, and DatabaseAppender classes are concrete implementations of the LogAppender interface, supporting logging to the console, file, and database, respectively.
    The LoggerConfig class holds the configuration settings for the logger, including the log level and the selected log appender.
    The Logger class is a singleton that provides the main logging functionality. It allows setting the configuration, logging messages at different levels, and provides convenience methods for each log level.
    The LoggingExample class demonstrates the usage of the logging framework, showcasing different log levels, changing the configuration, and logging from multiple threads.


## Low Level Design & Patterns Used

### Singleton Pattern
- Logger is implemented as a Singleton.
- Ensures a single global logging instance across the application.
- Prevents inconsistent logging behavior.
- Thread-safe lazy initialization.

### Strategy Pattern
- LogAppender interface defines the logging strategy.
- Console, File, and Database appenders are interchangeable strategies.
- Logging behavior can be changed at runtime without modifying Logger.

### Separation of Concerns
- Logger: orchestrates logging flow.
- LoggerConfig: holds log level and appender configuration.
- LogAppender: handles log output destination.
- LogMessage: represents log data and formatting.

### Open–Closed Principle (OCP)
- New appenders can be added without changing existing logger logic.
- Logger remains closed for modification but open for extension.

### Interface-Based Design
- Logger depends on interfaces, not concrete implementations.
- Enables loose coupling and easy extensibility.

### Encapsulation
- Internal state and synchronization logic are hidden inside Logger.
- External users interact only through public methods.

### Thread Safety
- Read-write locks protect concurrent access.
- Multiple goroutines can log safely.
- Configuration updates are synchronized.

### Factory Method Style Initialization
- Dedicated constructor functions for appenders and configuration.
- Object creation details are hidden from consumers.

### Config Object Pattern
- Logger behavior is driven by a single configuration object.
- Allows atomic updates to logging behavior.

### Extensibility-Oriented Design
- Architecture supports future enhancements such as:
  - asynchronous logging
  - structured logging formats
  - log rotation
  - distributed logging
