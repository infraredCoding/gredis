
import socket


HOST = "127.0.0.1"
PORT = 6379


def send_command(sock, *args):
    """Encode and send a RESP array command."""
    command = f"*{len(args)}\r\n"

    for arg in args:
        encoded = str(arg).encode()
        command += f"${len(encoded)}\r\n{arg}\r\n"

    sock.sendall(command.encode())


def read_response(sock):
    """Read a simple RESP response."""
    response = b""

    while not response.endswith(b"\r\n"):
        chunk = sock.recv(1)

        if not chunk:
            raise ConnectionError("Server disconnected")

        response += chunk

    return response.decode().strip()


def main():
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.connect((HOST, PORT))

        print("Connected to GRedis!")

        # SET name John
        print("\nSending SET command...")
        send_command(sock, "SET", "name", "John")

        response = read_response(sock)
        print("SET response:", response)

        # GET name
        print("\nSending GET command...")
        send_command(sock, "GET", "name")

        response = read_response(sock)
        print("GET response:", response)


if __name__ == "__main__":
    main()
