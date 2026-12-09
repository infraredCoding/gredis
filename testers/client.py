
import socket


HOST = "127.0.0.1"
PORT = 6379


def send_command(sock, *args):
    """Encode and send a RESP array command."""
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

    return data[:-2]

def read_response(sock):
    line = read_line(sock)

    if line.startswith(b"$"):
        length = int(line[1:])

        if length == -1:
            return None

        data = b""
        while len(data) < length + 2:
            chunk = sock.recv(length + 2 - len(data))
            if not chunk:
                raise ConnectionError("Server disconnected")
            data += chunk

        if data[length:] != b"\r\n":
            raise ConnectionError("Invalid bulk string terminator")

        return data[:length].decode(errors="replace")

    return line.decode(errors="replace")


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
