// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

sealed class Result<T, E> {
  const Result();

  R fold<R>({
    required R Function(T value) onSuccess,
    required R Function(E error) onFailure,
  }) {
    if (this is Success<T, E>) {
      return onSuccess((this as Success<T, E>).value);
    } else if (this is Failure<T, E>) {
      return onFailure((this as Failure<T, E>).error);
    }
    throw StateError('Unknown Result type: $runtimeType');
  }
}

class Success<T, E> extends Result<T, E> {
  final T value;
  const Success(this.value);
}

class Failure<T, E> extends Result<T, E> {
  final E error;
  const Failure(this.error);
}
