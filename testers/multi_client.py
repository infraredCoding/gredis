
import socket
import threading
import time

HOST = "127.0.0.1"
PORT = 6379


def send_command(sock, *args):
    command = f"*{len(args)}\r\n"

    for arg in args:
        encoded = str(arg).encode()
        command += f"${len(encoded)}\r\n{arg}\r\n"

    print(command.encode())
    sock.sendall(command.encode())


def read_line(sock):
    data = b""

    while not data.endswith(b"\r\n"):
        chunk = sock.recv(1)
        if not chunk:
            raise ConnectionError("Server disconnected")
        data += chunk

    return data[:-2].decode()


def read_response(sock):
    line = read_line(sock)

    if line.startswith("$"):
        length = int(line[1:])

        if length == -1:
            return None

        data = b""

        while len(data) < length + 2:
            chunk = sock.recv(length + 2 - len(data))
            if not chunk:
                raise ConnectionError("Server disconnected")
            data += chunk

        return data[:length].decode()

    return line


def client_a():
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.connect((HOST, PORT))

        print("[CLIENT A] Connected")

        print("[CLIENT A] Setting shared_key = Hello")
        send_command(sock, "SET", "shared_key", "Hello")
        print("[CLIENT A] Response:", read_response(sock))

        # Keep connection alive while B connects
        time.sleep(3)


def client_b():
    time.sleep(1)

    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.connect((HOST, PORT))

        print("[CLIENT B] Connected")

        print("[CLIENT B] Getting shared_key")
        send_command(sock, "GET", "shared_key")

        print("[CLIENT B] Response:", read_response(sock))


thread_a = threading.Thread(target=client_a)
thread_b = threading.Thread(target=client_b)

thread_a.start()
thread_b.start()

thread_a.join()
thread_b.join()
