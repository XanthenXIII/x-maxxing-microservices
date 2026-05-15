FROM ubuntu:22.04 AS builder

RUN apt-get update && apt-get install -y build-essential cmake git libsqlite3-dev && rm -rf /var/lib/apt/lists/*

WORKDIR /deps
RUN git clone --depth 1 --branch 1.3.0 https://github.com/oatpp/oatpp.git && cd oatpp && mkdir build && cd build && cmake -DCMAKE_BUILD_TYPE=Release .. && make -j$(nproc) && make install
RUN git clone --depth 1 --branch 1.3.0 https://github.com/oatpp/oatpp-sqlite.git && cd oatpp-sqlite && mkdir build && cd build && cmake -DCMAKE_BUILD_TYPE=Release .. && make -j$(nproc) && make install

WORKDIR /app
COPY . .
RUN mkdir -p build && cd build && cmake -DCMAKE_BUILD_TYPE=Release .. && make -j$(nproc)

FROM ubuntu:22.04
RUN apt-get update && apt-get install -y libsqlite3-0 && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /app/build/user-management-service .
COPY --from=builder /usr/local/lib/oatpp-1.3.0 /usr/local/lib/oatpp-1.3.0
ENV LD_LIBRARY_PATH=/usr/local/lib/oatpp-1.3.0:$LD_LIBRARY_PATH
RUN mkdir -p /data
ENV PORT=8081
EXPOSE 8081
CMD ["./user-management-service"]
